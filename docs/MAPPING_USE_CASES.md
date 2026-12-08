# Mapping files: backfill, drift checks and testing

A mapping file tells the FGA CLI how to turn JSON records into relationship tuples. Normally it runs on a stream of events: when a user joins an organization, your app emits an event and `fga mapping sync` writes the matching tuple.

Events only cover what changes after you start listening. This guide covers the rest: loading the data that was already there (backfill), checking that the store still matches your data and fixing it when it doesn't (drift check), and testing a mapping before it touches a store.

If you haven't written a mapping file yet, run `fga mapping init` to get a starter file, and see the [Mapping section of the README](../README.md#mapping) for every command and flag. The mapping language itself is defined in the mapper project: [`language-spec.md`](https://github.com/openfga/mapper/blob/main/docs/language-spec.md) covers rules, [`tuple_filters`](https://github.com/openfga/mapper/blob/main/docs/language-spec.md#tuple-filters) and [embedded tests](https://github.com/openfga/mapper/blob/main/docs/language-spec.md#embedded-tests), and [`tuple-write-spec.md`](https://github.com/openfga/mapper/blob/main/docs/tuple-write-spec.md) covers how the writes and deletes a mapping produces are applied to a store.

## Contents

- [The example used in this guide](#the-example-used-in-this-guide)
- [How it works](#how-it-works)
- [Take a snapshot](#take-a-snapshot)
- [Backfill](#backfill)
- [Drift check](#drift-check)
- [If your mapping uses tuple_filters](#if-your-mapping-uses-tuple_filters)
- [Other uses](#other-uses)
- [Quick reference](#quick-reference)

## The example used in this guide

Every command below runs against these three files. Copy them into an empty folder if you want to follow along.

`model.fga`, the authorization model:

```
model
  schema 1.1

type user

type organization
  relations
    define member: [user]
    define admin: [user]

type document
  relations
    define organization: [organization]
    define viewer: member from organization
```

`mapping.yaml`, the mapping your live sync already uses. Three rules write tuples when something is added. The other three, marked `action: delete`, remove them again: when an admin is demoted to member, when a user leaves an organization (a `membership_removed` event), and when a document is deleted (a `document_removed` event).

```yaml
version: "1"
rules:
  - name: "user joins an organization"
    when: input.type == "membership"
    tuples:
      - user: "user:{{ input.user_id }}"
        relation: "member"
        object: "organization:{{ input.org_id }}"

  - name: "user is an organization admin"
    when: input.type == "membership" && input.role == "admin"
    tuples:
      - user: "user:{{ input.user_id }}"
        relation: "admin"
        object: "organization:{{ input.org_id }}"

  - name: "user is not an organization admin"
    when: input.type == "membership" && input.role != "admin"
    action: delete
    tuples:
      - user: "user:{{ input.user_id }}"
        relation: "admin"
        object: "organization:{{ input.org_id }}"

  - name: "user leaves an organization"
    when: input.type == "membership_removed"
    action: delete
    tuples:
      - user: "user:{{ input.user_id }}"
        relation: "member"
        object: "organization:{{ input.org_id }}"
      - user: "user:{{ input.user_id }}"
        relation: "admin"
        object: "organization:{{ input.org_id }}"

  - name: "document belongs to an organization"
    when: input.type == "document"
    tuples:
      - user: "organization:{{ input.org_id }}"
        relation: "organization"
        object: "document:{{ input.doc_id }}"

  - name: "document is deleted"
    when: input.type == "document_removed"
    action: delete
    tuples:
      - user: "organization:{{ input.org_id }}"
        relation: "organization"
        object: "document:{{ input.doc_id }}"
```

Live sync can only remove the tuples the mapping has delete rules for. Without the "user leaves an organization" rule, a user who leaves keeps their `member` tuple, and so keeps access to every document in the organization. Deleting a tuple that isn't in the store is harmless, so the "user is not an organization admin" rule can run on every ordinary membership event.

`snapshot.jsonl`, your current data with one record per line (more on this [below](#take-a-snapshot)):

```json
{"type": "membership", "user_id": "anne", "org_id": "acme", "role": "admin"}
{"type": "membership", "user_id": "bob", "org_id": "acme", "role": "member"}
{"type": "document", "doc_id": "roadmap", "org_id": "acme"}
```

You'll also need [`jq`](https://jqlang.org) and an OpenFGA server. Point the CLI at your server, then create a store with the example model and save its ID, so you don't have to pass it to every command:

```bash
export FGA_API_URL=http://localhost:8080
export FGA_STORE_ID=$(fga store create --name mapping-demo --model model.fga | jq -r .store.id)
```

If you already have a store, set `FGA_STORE_ID` to its ID instead.

If your server needs credentials, see [Configuration](../README.md#configuration).

## How it works

The source of truth is your own data: the database or service your app reads from. The mapping file says how that data becomes tuples. Run a snapshot of your data through the mapping and you get the full list of tuples your store should contain. This guide calls them the *expected tuples*.

```
your data (snapshot)  →  mapping.yaml  →  expected tuples
```

From there:

- **Backfill** writes the expected tuples to the store.
- **Drift check** compares the expected tuples with what's in the store.

A snapshot describes what exists now, so it only triggers the rules that write tuples. Delete rules only matter to live sync, where an event says something went away. That's why the drift check is needed: when a delete event never reaches live sync, the snapshot can't replay it, and only comparing with the store finds the tuple that should be gone.

Use the mapping file your live sync already uses. Don't write a second one for backfills. That way the backfill writes exactly what the live sync would have written, and the drift check never reports a difference that only exists because two sets of rules disagree.

## Take a snapshot

A snapshot is an export of your current data, saved as [JSON Lines](https://jsonlines.org): one JSON object per line. Each line must look like an event your mapping already handles, so the mapping can't tell a snapshot record from a live event. It only contains things that exist, so it never has removal events like `membership_removed`.

For the example mapping, `snapshot.jsonl` needs one line per membership and one per document, with the fields the rules read:

```json
{"type": "membership", "user_id": "anne", "org_id": "acme", "role": "admin"}
{"type": "membership", "user_id": "bob", "org_id": "acme", "role": "member"}
{"type": "document", "doc_id": "roadmap", "org_id": "acme"}
```

How you get there depends on where your data lives: a database query, an API export, a CSV dump. Any tool works as long as the result has this shape. If your export is a JSON array, `jq` can reshape it in one line. Say `members.json` looks like this:

```json
[
  {"id": "anne", "org": "acme", "role": "admin"},
  {"id": "bob", "org": "acme", "role": "member"}
]
```

This command writes one membership line per entry, the first two lines above:

```bash
jq -c '.[] | {type: "membership", user_id: .id, org_id: .org, role: .role}' members.json > snapshot.jsonl
```

A few things to know:

- The snapshot must be complete. If the export fails partway through, run it again. Don't use a half-written file. A backfill from it would be missing data, and a drift check would flag every tuple it left out as stale.
- Records that match no rule produce nothing. That's fine for records you don't care about. Count the tuples you get (backfill step 3 shows how) so you notice when a whole kind of record is being skipped.
- Records missing a field stop the run. If a rule needs `input.org_id` and a record doesn't have one, `fga mapping evaluate` exits with an error that names the rule and the field. Fix the export, not the mapping.

## Backfill

A backfill is the first load. No syncing has happened yet, so your mapping hasn't written any tuples, and you want the store to start from the data you already have. The store may already hold tuples your mapping doesn't manage, and a backfill leaves those alone.

Because the backfill assumes the mapping hasn't written to the store yet, there's nothing to replace or remove, so `fga tuple write` (a bulk write that only adds tuples) is enough and you don't need `fga mapping sync`.

Once the mapping manages tuples in the store, use a [drift check](#drift-check) instead. A backfill only adds tuples, and a drift check also removes the ones that should be gone.

### 1. Start your live sync

This guide assumes your live sync is change-based: every change to your data (a user joins, a role changes, a user leaves) reaches `fga mapping sync` as an event. Start it before you take the snapshot. Your data keeps changing while you backfill, and with the sync running those changes reach the store instead of getting lost.

How events reach the sync depends on your event source. This example reads them from standard input, one JSON object per line:

```bash
your-event-consumer | fga mapping sync mapping.yaml --continue-on-error --quiet
```

- `--continue-on-error` skips an event that fails to evaluate or apply, prints it on stderr, and keeps going. Without it, sync stops at the first bad event. When it's done, sync exits non-zero if it skipped any. A skipped event is drift, so the [drift check](#drift-check) is what eventually repairs it.
- `--quiet` turns off the progress line, which is useful when the output goes to a log. Errors are still printed.

### 2. Take the snapshot

Export your data to `snapshot.jsonl` as described in [Take a snapshot](#take-a-snapshot).

### 3. Turn the snapshot into tuples

Run the snapshot through the mapping to get the list of tuples to write. Then count them and check that the number is exact, before anything touches the store. First work out how many tuples your data should produce: for the example, one `member` tuple per membership, one `admin` tuple per admin and one `organization` tuple per document. Count unique tuples, because `--aggregate` removes duplicates. This step runs on your machine and doesn't read from or write to the store.

```bash
fga mapping evaluate mapping.yaml --input snapshot.jsonl \
  --aggregate --writes-only --format json > tuples.json

jq length tuples.json
```

`jq length` prints the number of tuples: 4 here (two memberships, one admin, one document). It should match your number exactly. If it doesn't, find out why before you go on: a lower count means some records matched no rule, and a higher one means a rule matches more than you meant.

The flags:

- `--aggregate` removes duplicate tuples and stops with an error if two records ask for opposite things.
- `--writes-only` keeps only the tuples to write, as plain tuples that `fga tuple write` accepts as they are. It drops every `action: delete` tuple (here, the one that removes an `admin` tuple for Bob, who isn't an admin) and every rule that uses `tuple_filters`. Neither has anything to do in a first load.
- `--format json` writes one JSON array instead of one tuple per line.

If you see a `WARN unresolved tuple filter` line, your mapping uses `tuple_filters`. See [If your mapping uses tuple_filters](#if-your-mapping-uses-tuple_filters).

### 4. Write the tuples

Send the tuples to the store. `fga tuple write` exits successfully even when some tuples fail, so the `jq -e` part checks that `failed_count` is `0`:

```bash
fga tuple write --file tuples.json --hide-imported-tuples | jq -e '.failed_count == 0'
```

It prints `true` when every tuple was written. If it prints `false`, run the write again without `--hide-imported-tuples` and the `jq` part to see which tuples failed and why.

Running this again is safe. Tuples that already exist are skipped.

### 5. Spot-check

Ask the store a question you already know the answer to. Bob is a member of Acme, and Acme owns the roadmap, so Bob should be able to view it:

```bash
fga query check user:bob viewer document:roadmap
```

You should see `"allowed":true`:

```json
{"allowed":true,"resolution":""}
```

### 6. Run a drift check

If something was removed from your data after you took the snapshot, live sync removed its tuple (as long as the mapping has a delete rule for it), but step 4 wrote it back from the snapshot. Run a [drift check](#drift-check) to find those tuples and remove them, and keep running it on a schedule from then on.

### Notes

- A backfill only adds tuples and never removes any. Removing old tuples is the drift check's job.
- `fga tuple write` sends the file in batches for you. For hundreds of thousands of tuples, add `--max-rps 50` (or whatever your server handles) so you don't overload it. If a run stops halfway, run the same command again.

## Drift check

Drift is when your store no longer matches your data. A drift check finds the differences, and its last step reconciles them.

The drift check isn't optional. Its main job is catching tuples that should have been deleted. Live sync removes a tuple only when a delete event reaches it, and if that event is lost, the tuple stays and someone keeps access they should have lost. Nothing else repairs that: replaying the snapshot can't, because a snapshot has no record of something that no longer exists, and [`tuple_filters`](#if-your-mapping-uses-tuple_filters) can't either. Run the drift check [on a schedule](#6-run-it-on-a-schedule).

Drift happens when:

- your live sync was stopped, failed on some events, skipped them with `--continue-on-error`, or was down for longer than your event source keeps history;
- something changed without sending an event, like a bulk update or delete straight in the database;
- someone edited the store by hand;
- you changed the mapping, and older tuples still follow the old rules.

A drift check produces two lists:

- **Missing:** expected, but not in the store. Someone lacks access they should have.
- **Stale:** in the store, but not expected. Someone has access they should no longer have.

### Before you start

The drift check only compares the kinds of tuple the mapping writes, listed by hand in an `IN(...)` filter (see [step 2](#2-read-the-store)). Two things must be true before you let step 5 delete anything:

- **The mapping must be the only thing that writes those kinds of tuple.** The drift check treats every stored tuple of those kinds that isn't in the snapshot as stale. If your app also writes `member` tuples on organizations some other way, they're all listed as stale, and step 5 deletes them. If something else writes the same kinds, move those writes into the mapping first, or don't use the repair step.
- **The `IN(...)` list must match the mapping.** It's a hand-kept copy of the relations and object types the mapping writes, the same kind of second set of rules [How it works](#how-it-works) warns against. Review it every time the mapping changes, as part of the same change.

### 1. Work out the expected tuples

Steps 1 to 3 make up one script, `drift-check.sh`. Run it as a script rather than pasting the commands into a terminal: `set -euo pipefail` makes it stop at the first command that fails. Without it, a failed `evaluate` leaves `tuples.json` empty, every tuple in the store looks stale, and step 5 would delete them all.

Take a fresh snapshot as described in [Take a snapshot](#take-a-snapshot). The first part of the script turns it into tuples, checks that the result is a JSON array, and writes the tuples as a sorted list with one tuple per line so they can be compared with the store:

```bash
#!/usr/bin/env bash
set -euo pipefail

fga mapping evaluate mapping.yaml --input snapshot.jsonl \
  --aggregate --writes-only --format json > tuples.json
jq -e 'type == "array"' tuples.json > /dev/null
jq -r '.[] | [.user, .relation, .object] | @tsv' tuples.json | sort -u > expected.txt
```

The `evaluate` command is the same as backfill step 3. `jq -e` exits with an error if `tuples.json` isn't an array, for example when it's empty. The last line turns each tuple into one tab-separated line, `user relation object`, so it's easy to compare.

### 2. Read the store

The next part reads the tuples in the store, checks that the result is an array, keeps only the kinds the mapping writes, and writes them as a sorted list in the same format as `expected.txt`:

```bash
fga tuple read --max-pages 0 --output-format simple-json > store.json
jq -e 'type == "array"' store.json > /dev/null
jq -r '.[]
    | select("\(.relation) \(.object | split(":")[0])" | IN(
        "member organization",
        "admin organization",
        "organization document"
      ))
    | [.user, .relation, .object] | @tsv' store.json \
  | sort -u > stored.txt
```

`--max-pages 0` reads every tuple in the store.

Don't skip the `IN(...)` list. Your app may write tuples of its own that the mapping knows nothing about, and without the list they would all look stale. Check the [prerequisites](#before-you-start) before you rely on it.

Each entry is a relation followed by an object type, one per kind of tuple the mapping writes:

| Entry | Comes from the rule |
| --- | --- |
| `member organization` | user joins an organization |
| `admin organization` | user is an organization admin |
| `organization document` | document belongs to an organization |

When you add a rule to the mapping, add its entry here too. When you remove a rule, or change the relation or type it writes, keep the old entry until the drift check has cleaned up the old tuples. If you drop it, those tuples are filtered out and never show up as stale.

### 3. Compare

The last part splits the differences into two files, tuples you expected but the store doesn't have and tuples the store has but you didn't expect, then counts the lines in each:

```bash
comm -23 expected.txt stored.txt > missing.txt   # expected, not in the store
comm -13 expected.txt stored.txt > stale.txt     # in the store, not expected
wc -l missing.txt stale.txt
```

Save the three parts as `drift-check.sh`, make it executable, and run it:

```bash
chmod +x drift-check.sh
./drift-check.sh
```

When the store matches, you'll see:

```
0 missing.txt
0 stale.txt
0 total
```

Two zeros means you're done.

If either file has lines, open it. Here's what it looks like when Bob's tuple was lost and Dave was added by hand:

```
$ cat missing.txt
user:bob	member	organization:acme

$ cat stale.txt
user:dave	member	organization:acme
```

### 4. Confirm

Your snapshot and your store were read at slightly different times, and your live sync may still be delivering events from that gap. Wait a little longer than your sync usually takes to deliver an event, take a fresh snapshot, and run `./drift-check.sh` again. Lines that disappear were just delay. Lines that show up both times are almost certainly real drift.

### 5. Repair

**Missing tuples:** turn `missing.txt` into JSON and write it. Write only these lines, not all of `tuples.json`: if someone lost access after you took the snapshot, writing the whole file would give it back.

```bash
jq -R -n '[inputs | split("\t") | {user: .[0], relation: .[1], object: .[2]}]' missing.txt > missing.json

fga tuple write --file missing.json --hide-imported-tuples | jq -e '.failed_count == 0'
```

**Stale tuples:** check the [prerequisites](#before-you-start) and read `stale.txt` carefully first. Deleting a tuple takes access away from someone. When you're sure, turn the file into JSON the same way and delete:

```bash
jq -R -n '[inputs | split("\t") | {user: .[0], relation: .[1], object: .[2]}]' stale.txt > stale.json

fga tuple delete --file stale.json
```

Run `./drift-check.sh` once more. You should see two zeros.

### 6. Run it on a schedule

Run the drift check regularly, not just after a backfill: it's the only thing that catches a lost delete event. Schedule a job (cron, your CI's scheduled pipelines, or similar) that takes a fresh snapshot, runs `drift-check.sh`, and alerts someone when there's drift. This line exits non-zero when the drift check fails or when either file has lines, so the job can fail on it:

```bash
./drift-check.sh && test ! -s missing.txt && test ! -s stale.txt
```

How often depends on how long you can accept someone keeping access they should have lost. Daily is a reasonable start. Leave the repair to a person, so someone reads `stale.txt` before anything is deleted.

### Notes

- The check compares user, relation and object only. If your tuples have [conditions](https://openfga.dev/docs/modeling/conditions), a tuple whose condition changed won't show up as drift.
- Changing the authorization model can change who has access without changing a single tuple. The drift check only looks at tuples, so it won't catch that.
- `fga tuple read --max-pages 0` holds the whole store in memory. For millions of tuples, read page by page with the [Read API](https://openfga.dev/api/service) instead.

## If your mapping uses tuple_filters

`tuple_filters` is a rule option for values that get replaced rather than added, like a user's roles in an organization. The rule reads what the store holds for that user or object and swaps it for the new tuples. See [Tuple Filters](https://github.com/openfga/mapper/blob/main/docs/language-spec.md#tuple-filters) in the language spec for the rule syntax, and [`tuple-write-spec.md`](https://github.com/openfga/mapper/blob/main/docs/tuple-write-spec.md) for how sync reads, compares and writes.

For example, this rule could replace the first three rules of the example mapping. On every membership event, sync reads all of that user's tuples on that organization and replaces them with `member`, plus `admin` if the role is admin, so a demotion removes `admin` without a separate delete rule:

```yaml
  - name: "user's roles in an organization"
    when: input.type == "membership"
    tuple_filters:
      - user: "user:{{ input.user_id }}"
        object: "organization:{{ input.org_id }}"
    tuples:
      - user: "user:{{ input.user_id }}"
        relation: "member"
        object: "organization:{{ input.org_id }}"
      - when: input.role == "admin"
        user: "user:{{ input.user_id }}"
        relation: "admin"
        object: "organization:{{ input.org_id }}"
```

This repairs some drift on its own: the next time a membership record for Anne and Acme reaches sync, whatever the store holds for that pair is replaced with the right tuples. It can't recover a missed deletion, though. If Anne leaves and the `membership_removed` event is lost, no record for Anne and Acme ever arrives again, in live events or in the snapshot, so the filter never runs. You still need the delete rule and the [drift check](#drift-check), and the [prerequisites](#before-you-start) still apply.

That read needs a store, so `--writes-only` leaves those rules out and prints a warning:

```
WARN unresolved tuple filter (needs a store to expand): action=patch user=user:anne relation= object=organization:acme
```

Build `tuples.json` this way instead. Without `--writes-only`, the output keeps those rules in a separate list, `tuple_filter_operations`, and the `jq` part merges their tuples with the ordinary ones into one array:

```bash
fga mapping evaluate mapping.yaml --input snapshot.jsonl --aggregate --format json \
  | jq '[.writes[], .tuple_filter_operations[].tuples[]]' > tuples.json
```

Everything else in the backfill and the drift check stays the same. Any tuples a filter would have replaced show up as stale in the next drift check. To check that a filter covers every tuple its rule writes, add a [test](#test-rules-that-use-tuple_filters).

## Other uses

Everything here except the last section works offline, with no store, so it's safe to run anywhere, including CI.

### Try a mapping by hand

To see what a rule does with a record, start an interactive session. Paste a JSON record and it prints the tuples that record produces. Type `:reload` after you edit the file, or `:quit` to exit.

```bash
fga mapping evaluate mapping.yaml -i
```

### Check the mapping against your model

Check that every type and relation the mapping writes exists in your model. This catches typos before they reach the store:

```bash
fga mapping validate --model-file model.fga mapping.yaml
```

```
mapping is valid (6 rules)
```

If a rule had `owner` where the model says `admin`, you'd get:

```
rule "user is an organization admin": relation "owner" on type "organization": relation does not exist on type
```

### Write tests next to your rules

Add a `tests` block to the bottom of `mapping.yaml`. Each test gives an input record and the tuples you expect back. A tuple with `action: delete` is one the record should remove; without `action`, it's one to write. The [Embedded Tests](https://github.com/openfga/mapper/blob/main/docs/language-spec.md#embedded-tests) section of the language spec lists every field.

```yaml
tests:
  - name: "admins are also members"
    input: {type: "membership", user_id: "anne", org_id: "acme", role: "admin"}
    expect_tuples:
      - {user: "user:anne", relation: "member", object: "organization:acme"}
      - {user: "user:anne", relation: "admin", object: "organization:acme"}

  - name: "demoted admins lose admin"
    input: {type: "membership", user_id: "anne", org_id: "acme", role: "member"}
    expect_tuples:
      - {user: "user:anne", relation: "member", object: "organization:acme"}
      - {user: "user:anne", relation: "admin", object: "organization:acme", action: "delete"}

  - name: "leaving removes every role"
    input: {type: "membership_removed", user_id: "anne", org_id: "acme"}
    expect_tuples:
      - {user: "user:anne", relation: "member", object: "organization:acme", action: "delete"}
      - {user: "user:anne", relation: "admin", object: "organization:acme", action: "delete"}

  - name: "other events are ignored"
    input: {type: "login", user_id: "anne"}
    expect_tuples: []
```

Then run them:

```bash
fga mapping test mapping.yaml
```

When they pass, you'll see:

```
PASS  admins are also members (0ms)
PASS  demoted admins lose admin (0ms)
PASS  leaving removes every role (0ms)
PASS  other events are ignored (0ms)

4 passed, 0 failed (0ms)
```

When a test fails, the output lists the tuples that were missing and the ones that were extra. Here the test expected `owner` but the rule produces `admin`. The counts match, but the tuples don't:

```
--- FAIL: admins are also members
    expected 2 tuples, got 2

    missing (expected but not produced):
      - user:anne  owner  organization:acme  [write]

    extra (produced but not expected):
      + user:anne  admin  organization:acme  [write]
```

The removal tests matter as much as the others: they're what tells you live sync can take access away. The last test uses `expect_tuples: []` to check that an unrelated event produces nothing. That catches a `when` condition that matches more than you meant.

### Test rules that use tuple_filters

For a rule with `tuple_filters`, a test can also check the filters the rule produces, with `expect_tuple_filters`, and check that every tuple it writes falls inside one of those filters, with `assert_writes_covered_by_filter: true`. This test is for the [`tuple_filters` rule](#if-your-mapping-uses-tuple_filters) shown earlier:

```yaml
tests:
  - name: "a membership replaces the user's roles"
    input: {type: "membership", user_id: "anne", org_id: "acme", role: "admin"}
    expect_tuples:
      - {user: "user:anne", relation: "member", object: "organization:acme"}
      - {user: "user:anne", relation: "admin", object: "organization:acme"}
    expect_tuple_filters:
      - {user: "user:anne", object: "organization:acme"}
    assert_writes_covered_by_filter: true
```

The coverage check catches tuples no filter would ever clean up. Say the filter had `relation: "member"`. It would still write the `admin` tuple, but the filter would only read `member` tuples, so nothing would remove `admin` after a demotion. With `assert_writes_covered_by_filter: true`, that test fails even though the tuples and filters are what it expects. Without the assertion, it passes, and you'd only find out when `fga mapping sync` rejects the record. See [Tuple Filter Coverage Validation](https://github.com/openfga/mapper/blob/main/docs/language-spec.md#tuple-filter-coverage-validation) in the language spec.

### Run the checks in CI

Both commands exit non-zero on failure, so they work as a CI step as they are:

```bash
fga mapping validate --model-file model.fga mapping.yaml
fga mapping test mapping.yaml
```

Add `--format junit --output-file results.xml` to `fga mapping test` if your CI shows JUnit reports.

### See what a mapping change will do

Before you deploy a new version of a mapping, run your snapshot through the old file and the new one (`mapping-new.yaml` here) and compare the tuples they produce:

```bash
diff <(fga mapping evaluate mapping.yaml --input snapshot.jsonl --aggregate) \
     <(fga mapping evaluate mapping-new.yaml --input snapshot.jsonl --aggregate)
```

If the new mapping uses `owner` everywhere the old one used `admin`, you'd see:

```
2c2
< {"op":"write","user":"user:anne","relation":"admin","object":"organization:acme"}
---
> {"op":"write","user":"user:anne","relation":"owner","object":"organization:acme"}
4c4
< {"op":"delete","user":"user:bob","relation":"admin","object":"organization:acme"}
---
> {"op":"delete","user":"user:bob","relation":"owner","object":"organization:acme"}
```

Each `<` line is a tuple only the old mapping produces, and each `>` line is one only the new mapping produces. Without `--writes-only`, the output includes deletes too, so you also see the delete rules change. Once the new mapping is live, a [drift check](#drift-check) with it adds the new tuples and lists the old ones as stale, so existing data catches up too. Keep the old entry in the `IN(...)` list until then (see [step 2](#2-read-the-store)), or the old tuples won't show up.

### Preview what sync would do to a store

To see what `fga mapping sync` would change before it changes anything, add `--dry-run`. It prints the writes and deletes sync would make, without making them. This one reads your store. `events.jsonl` is a file of events in the same format as the snapshot.

```bash
fga mapping sync mapping.yaml --input events.jsonl --dry-run > planned.jsonl
```

It's most useful for rules with `tuple_filters`, where the deletes depend on what's already stored. Each event is previewed against the store as it is now, not as earlier events in the file would leave it, so with `tuple_filters` the planned deletes can differ from a real run. Don't use it as a drift check: it lists writes even for tuples that already exist.

## Quick reference

| I want to... | Command |
| --- | --- |
| Start a new mapping file | `fga mapping init` |
| Try a mapping by hand | `fga mapping evaluate mapping.yaml -i` |
| Check a mapping against my model | `fga mapping validate --model-file model.fga mapping.yaml` |
| Run the tests in a mapping file | `fga mapping test mapping.yaml` |
| Turn a snapshot into tuples | `fga mapping evaluate mapping.yaml --input snapshot.jsonl --aggregate --writes-only --format json > tuples.json` |
| Write tuples to the store | `fga tuple write --file tuples.json --hide-imported-tuples` |
| Read every tuple in the store | `fga tuple read --max-pages 0 --output-format simple-json` |
| Run a drift check | `./drift-check.sh` (see [Drift check](#drift-check)) |
| Delete tuples from a file | `fga tuple delete --file stale.json` |
| Apply live events to the store | `fga mapping sync mapping.yaml --input events.jsonl --continue-on-error --quiet` |
| Preview what sync would change | `fga mapping sync mapping.yaml --input events.jsonl --dry-run` |
