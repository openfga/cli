# Mapping files: backfill, drift checks and testing

A mapping file tells the FGA CLI how to turn JSON records into relationship tuples. Normally it runs on a stream of events: when a user joins an organization, your app emits an event and `fga mapping sync` writes the matching tuple.

Events only cover what changes after you start listening. This guide covers the rest: loading the data that was already there (backfill), checking that the store still matches your data and fixing it when it doesn't (drift check), and testing a mapping before it touches a store.

If you haven't written a mapping file yet, run `fga mapping init` to get a starter file, and see the [Mapping section of the README](../README.md#mapping) for every command and flag.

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

`mapping.yaml`, the mapping your live sync already uses:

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

  - name: "document belongs to an organization"
    when: input.type == "document"
    tuples:
      - user: "organization:{{ input.org_id }}"
        relation: "organization"
        object: "document:{{ input.doc_id }}"
```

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

Use the mapping file your live sync already uses. Don't write a second one for backfills. That way the backfill writes exactly what the live sync would have written, and the drift check never reports a difference that only exists because two sets of rules disagree.

## Take a snapshot

A snapshot is an export of your current data, saved as [JSON Lines](https://jsonlines.org): one JSON object per line. Each line must look like an event your mapping already handles, so the mapping can't tell a snapshot record from a live event.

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

Once the mapping manages tuples in the store, use a [drift check](#drift-check) instead. A backfill only adds tuples, and a drift check also removes the ones that should be gone.

### 1. Start your live sync

This guide assumes your live sync is change-based: every change to your data (a user joins, a role changes, a user leaves) reaches `fga mapping sync` as an event. Start it before you take the snapshot. Your data keeps changing while you backfill, and with the sync running those changes reach the store instead of getting lost.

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
- `--writes-only` produces plain tuples that `fga tuple write` accepts as they are.
- `--format json` writes one JSON array instead of one tuple per line.

If you see a `WARN unresolved tuple filter` line, your mapping uses `tuple_filters`. See [If your mapping uses tuple_filters](#if-your-mapping-uses-tuple_filters).

### 4. Write the tuples

Send the tuples to the store:

```bash
fga tuple write --file tuples.json --hide-imported-tuples
```

It prints a summary:

```json
{"failed_count":0,"successful_count":4,"time_spent":"2.7ms","total_count":4}
```

`failed_count` must be `0`. Check the number itself: the command exits successfully even when some tuples fail. If any fail, run it without `--hide-imported-tuples` to see which ones and why.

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

If something was removed from your data after you took the snapshot, the live sync deleted its tuple, but step 4 wrote it back from the snapshot. Run a [drift check](#drift-check) to find those tuples and remove them.

### Notes

- A backfill only adds tuples and never removes any. Removing old tuples is the drift check's job.
- `fga tuple write` sends the file in batches for you. For hundreds of thousands of tuples, add `--max-rps 50` (or whatever your server handles) so you don't overload it. If a run stops halfway, run the same command again.

## Drift check

Drift is when your store no longer matches your data. A drift check finds the differences, and its last step reconciles them. Drift happens when:

- your live sync was stopped, failed on some events, or was down for longer than your event source keeps history;
- something changed without sending an event, like a bulk update straight in the database;
- someone edited the store by hand;
- you changed the mapping, and older tuples still follow the old rules.

A drift check produces two lists:

- **Missing:** expected, but not in the store. Someone lacks access they should have.
- **Stale:** in the store, but not expected. Someone has access they should no longer have.

### 1. Work out the expected tuples

Take a fresh snapshot as described in [Take a snapshot](#take-a-snapshot). Then turn it into tuples, and write them as a sorted list with one tuple per line so they can be compared with the store:

```bash
fga mapping evaluate mapping.yaml --input snapshot.jsonl \
  --aggregate --writes-only --format json > tuples.json &&
jq -r '.[] | [.user, .relation, .object] | @tsv' tuples.json | sort -u > expected.txt
```

The first command is the same as backfill step 3. The second turns each tuple into one tab-separated line, `user relation object`, so it's easy to compare. The `&&` runs it only if the first one succeeds.

If `evaluate` prints an error, fix it before you go on. With no expected tuples, every tuple in the store would look stale.

### 2. Read the store

Read the tuples in the store, keep only the kinds the mapping writes, and write them as a sorted list in the same format as `expected.txt`:

```bash
fga tuple read --max-pages 0 --output-format simple-json \
  | jq -r '.[]
      | select("\(.relation) \(.object | split(":")[0])" | IN(
          "member organization",
          "admin organization",
          "organization document"
        ))
      | [.user, .relation, .object] | @tsv' \
  | sort -u > stored.txt
```

`--max-pages 0` reads every tuple in the store.

Don't skip the `IN(...)` list. Your app may write tuples of its own that the mapping knows nothing about. Those would all look stale, so the list keeps only the kinds of tuple the mapping writes.

This only works if the mapping is the only thing that writes those kinds. If your app also writes `member` tuples on organizations some other way, the drift check lists them as stale and step 5 would delete them.

Each entry is a relation followed by an object type, one per tuple in your mapping:

| Entry | Comes from the rule |
| --- | --- |
| `member organization` | user joins an organization |
| `admin organization` | user is an organization admin |
| `organization document` | document belongs to an organization |

When you add a rule to the mapping, add its entry here too. When you remove a rule, or change the relation or type it writes, keep the old entry until the drift check has cleaned up the old tuples. If you drop it, those tuples are filtered out and never show up as stale.

### 3. Compare

Split the differences into two files: tuples you expected but the store doesn't have, and tuples the store has but you didn't expect. Then count the lines in each:

```bash
comm -23 expected.txt stored.txt > missing.txt   # expected, not in the store
comm -13 expected.txt stored.txt > stale.txt     # in the store, not expected
wc -l missing.txt stale.txt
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

Your snapshot and your store were read at slightly different times, and your live sync may still be delivering events from that gap. Wait a little longer than your sync usually takes to deliver an event, then run steps 1 to 3 again. Lines that disappear were just delay. Lines that show up both times are almost certainly real drift.

### 5. Repair

**Missing tuples:** turn `missing.txt` into JSON and write it. Write only these lines, not all of `tuples.json`: if someone lost access after you took the snapshot, writing the whole file would give it back.

```bash
jq -R -n '[inputs | split("\t") | {user: .[0], relation: .[1], object: .[2]}]' missing.txt > missing.json

fga tuple write --file missing.json --hide-imported-tuples
```

**Stale tuples:** read `stale.txt` carefully first. Deleting a tuple takes access away from someone. When you're sure, turn the file into JSON the same way and delete:

```bash
jq -R -n '[inputs | split("\t") | {user: .[0], relation: .[1], object: .[2]}]' stale.txt > stale.json

fga tuple delete --file stale.json
```

Run steps 1 to 3 once more. You should see two zeros.

### Notes

- The check compares user, relation and object only. If your tuples have [conditions](https://openfga.dev/docs/modeling/conditions), a tuple whose condition changed won't show up as drift.
- Changing the authorization model can change who has access without changing a single tuple. The drift check only looks at tuples, so it won't catch that.
- `fga tuple read --max-pages 0` holds the whole store in memory. For millions of tuples, read page by page with the [Read API](https://openfga.dev/api/service) instead.
- Running a drift check on a schedule, weekly for example, tells you whether your live sync is keeping up.

## If your mapping uses tuple_filters

`tuple_filters` is a rule option for values that get replaced rather than added, like a user's single role in an organization. The rule reads what the store holds for that user or object and swaps it for the new tuples. That needs a store to read from, so `--writes-only` leaves those rules out and prints a warning:

```
WARN unresolved tuple filter (needs a store to expand): action=patch user=user:anne relation= object=organization:acme
```

Build `tuples.json` this way instead. Without `--writes-only`, the output keeps those rules in a separate list, `tuple_filter_operations`, and the `jq` part merges their tuples with the ordinary ones into one array:

```bash
fga mapping evaluate mapping.yaml --input snapshot.jsonl --aggregate --format json \
  | jq '[.writes[], .tuple_filter_operations[].tuples[]]' > tuples.json
```

Everything else in the backfill and the drift check stays the same. Any tuples a filter would have replaced show up as stale in the next drift check.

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
mapping is valid (3 rules)
```

If a rule had `owner` where the model says `admin`, you'd get:

```
rule "user is an organization admin": relation "owner" on type "organization": relation does not exist on type
```

### Write tests next to your rules

Add a `tests` block to the bottom of `mapping.yaml`. Each test gives an input record and the tuples you expect back:

```yaml
tests:
  - name: "admins are also members"
    input: {type: "membership", user_id: "anne", org_id: "acme", role: "admin"}
    expect_tuples:
      - {user: "user:anne", relation: "member", object: "organization:acme"}
      - {user: "user:anne", relation: "admin", object: "organization:acme"}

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
PASS  other events are ignored (0ms)

2 passed, 0 failed (0ms)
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

The second test uses `expect_tuples: []` to check that an unrelated event produces nothing. That catches a `when` condition that matches more than you meant.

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

If the new mapping writes `owner` where the old one wrote `admin`, you'd see:

```
2c2
< {"op":"write","user":"user:anne","relation":"admin","object":"organization:acme"}
---
> {"op":"write","user":"user:anne","relation":"owner","object":"organization:acme"}
```

Each `<` line is a tuple only the old mapping produces, and each `>` line is one only the new mapping produces. Once the new mapping is live, a [drift check](#drift-check) with it adds the new tuples and lists the old ones as stale, so existing data catches up too. Keep the old entry in the `IN(...)` list until then (see [step 2](#2-read-the-store)), or the old tuples won't show up.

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
| Delete tuples from a file | `fga tuple delete --file stale.json` |
| Apply live events to the store | `fga mapping sync mapping.yaml --input events.jsonl` |
| Preview what sync would change | `fga mapping sync mapping.yaml --input events.jsonl --dry-run` |
