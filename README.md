# OpenFGA CLI

A cross-platform CLI to interact with an OpenFGA server

[![Go Reference](https://pkg.go.dev/badge/github.com/openfga/cli.svg)](https://pkg.go.dev/github.com/openfga/cli)
[![Release](https://img.shields.io/github/v/release/openfga/cli?sort=semver&color=green)](https://github.com/openfga/cli/releases)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](./LICENSE)
[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fopenfga%2Fcli.svg?type=shield)](https://app.fossa.com/projects/git%2Bgithub.com%2Fopenfga%2Fcli?ref=badge_shield)
[![X](https://img.shields.io/twitter/follow/openfga?color=%23179CF0&logo=x "@openfga on X")](https://x.com/openfga)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/openfga/cli/badge?label=OpenSSF%20Scorecard)](https://securityscorecards.dev/viewer/?uri=github.com/openfga/cli)
[![Join our community](https://img.shields.io/badge/slack-cncf_%23openfga-40abb8.svg?logo=slack)](https://openfga.dev/community)

## Table of Contents
- [About OpenFGA](#about)
- [Resources](#resources)
- [Installation](#installation)
- [Building from Source](#building-from-source)
- [Usage](#usage)
  - [Configuration](#configuration)
  - [Custom Headers](#custom-headers)
  - [Commands](#commands)
    - [Stores](#stores)
      - [List All Stores](#list-stores)
      - [Create a Store](#create-store)
      - [Import a Store](#import-store)
      - [Export a Store](#export-store)
      - [Get a Store](#get-store)
      - [Delete a Store](#delete-store)
    - [Authorization Models](#authorization-models)
      - [Read Authorization Models](#read-authorization-models)
      - [Write Authorization Model](#write-authorization-model)
      - [Read a Single Authorization Model](#read-a-single-authorization-model)
      - [Read the Latest Authorization Model](#read-the-latest-authorization-model)
      - [Validate an Authorization Model](#validate-an-authorization-model)
      - [Run Tests on an Authorization Model](#run-tests-on-an-authorization-model)
      - [Transform an Authorization Model](#transform-an-authorization-model)
    - [Relationship Tuples](#relationship-tuples)
      - [Read Relationship Tuple Changes (Watch)](#read-relationship-tuple-changes-watch)
      - [Read Relationship Tuples](#read-relationship-tuples)
      - [Write Relationship Tuples](#write-relationship-tuples)
      - [Delete Relationship Tuples](#delete-relationship-tuples)
    - [Relationship Queries](#relationship-queries)
      - [Check](#check)
      - [Expand](#expand)
      - [List Objects](#list-objects)
      - [List Relations](#list-relations)
      - [List Users](#list-users)
    - [Mapping](#mapping)
      - [Validate a Mapping File](#validate-mapping)
      - [Run Embedded Tests](#test-mapping)
      - [Scaffold a Mapping File](#init-mapping)
      - [Evaluate Against JSON Input](#run-mapping)
      - [Sync to Store](#sync-mapping)
    - [API Requests](#api-requests)
- [Contributing](#contributing)
- [License](#license)


## About
[OpenFGA](https://openfga.dev) is an open source Fine-Grained Authorization solution inspired by [Google's Zanzibar paper](https://research.google/pubs/pub48190/). It was created by the FGA team at [Auth0/Okta](https://auth0.com) based on [Auth0 Fine-Grained Authorization (FGA)](https://fga.dev), available under [a permissive license (Apache-2)](https://github.com/openfga/rfcs/blob/main/LICENSE) and welcomes community contributions.

OpenFGA is designed to make it easy for application builders to model their permission layer, and to add and integrate fine-grained authorization into their applications. OpenFGA’s design is optimized for reliability and low latency at a high scale.

## Resources

- [OpenFGA Documentation](https://openfga.dev/docs)
- [OpenFGA API Documentation](https://openfga.dev/api/service)
- [Zanzibar Academy](https://zanzibar.academy)
- [Google's Zanzibar Paper (2019)](https://research.google/pubs/pub48190/)

## Installation

### Brew
```shell
brew install openfga/tap/fga
```

### Linux (deb, rpm and apk) packages
Download the .deb, .rpm or .apk packages from the [releases page](https://github.com/openfga/cli/releases).

Debian:
```shell
sudo apt install ./fga_<version>_linux_<arch>.deb
```

Fedora:
```shell
sudo dnf install ./fga_<version>_linux_<arch>.rpm
```

Alpine Linux:
```shell
sudo apk add --allow-untrusted ./fga_<version>_linux_<arch>.apk
```

### Windows

via [Scoop](https://scoop.sh/)
```shell
scoop install openfga
```

### Docker
```shell
docker pull openfga/cli; docker run -it openfga/cli
```

The Docker image is multi-platform and includes the system CA certificates needed for endpoints that use publicly trusted certificate authorities. Private or internal CAs still need to be provided by the user.

### Go

```shell
go install github.com/openfga/cli/cmd/fga@latest
```

### Manually
Download the pre-compiled binaries from the [releases page](https://github.com/openfga/cli/releases).

## Building from Source

Make sure you have Go 1.25 or later installed. See the [Go downloads](https://go.dev/dl/) page.

1. Clone the repo to a local directory, and navigate to that directory:

   ```bash
   git clone https://github.com/openfga/cli.git && cd cli
   ```

2. Then use the build command:

   ```bash
   go build -o ./dist/fga ./cmd/fga/main.go
   ```

   or if you have `make` installed, just run:

   ```bash
   make build
   ```

3. Run the OpenFGA CLI with:

   ```bash
   ./dist/fga
   ```

## Usage

### Configuration

For any command that interacts with an OpenFGA server, these configuration values can be passed (where applicable)

| Name                   | Flag                 | CLI                    | ~/.fga.yaml        |
|------------------------|----------------------|------------------------|--------------------|
| API Url                | `--api-url`          | `FGA_API_URL`          | `api-url`          |
| Shared Secret          | `--api-token`        | `FGA_API_TOKEN`        | `api-token`        |
| Client ID              | `--client-id`        | `FGA_CLIENT_ID`        | `client-id`        |
| Client Secret          | `--client-secret`    | `FGA_CLIENT_SECRET`    | `client-secret`    |
| Scopes                 | `--api-scopes`       | `FGA_API_SCOPES`       | `api-scopes`       |
| Token Issuer           | `--api-token-issuer` | `FGA_API_TOKEN_ISSUER` | `api-token-issuer` |
| Token Audience         | `--api-audience`     | `FGA_API_AUDIENCE`     | `api-audience`     |
| Store ID               | `--store-id`         | `FGA_STORE_ID`         | `store-id`         |
| Authorization Model ID | `--model-id`         | `FGA_MODEL_ID`         | `model-id`         |
| Custom Headers         | `--custom-headers`   | `FGA_CUSTOM_HEADERS`   | `custom-headers`   |

If you are authenticating with a shared secret, you should specify the API Token value. If you are authenticating using OAuth, you should specify the Client ID, Client Secret, API Audience and Token Issuer. For example:

```
# Note: This example is for Auth0 FGA
api-url: https://api.us1.fga.dev
client-id: 4Zb..UYjaHreLKOJuU8
client-secret: J3...2pBwiauD
api-audience: https://api.us1.fga.dev/
api-token-issuer: auth.fga.dev
store-id: 01H0H015178Y2V4CX10C2KGHF4
```

#### Config File Locations

When no `--config` flag is passed, the CLI looks for a `.fga.yaml` (or `.fga.yml`) file in, in order:

1. The os-specific config directory (for example `~/.config` on Linux, `~/Library/Application Support` on macOS, `%AppData%` on Windows)
2. The `fga` subdirectory of that config directory (for example `~/.config/fga`)
3. The current user's home directory

The first file found is used; the remaining locations are not read and are not merged in. The CLI prints `Using config file: <path>` to stderr. Flags and `FGA_*` environment variables take precedence over the file.

To use a config file kept alongside a project, name it explicitly:

```shell
fga --config ./.fga.yaml store list
```

Or set the equivalent `FGA_*` environment variables from the table above.

> **Note:** versions 0.7.0 through 0.8.2 treated a `.fga.yaml` from the current working directory as the highest precedence. If you relied on that, switch to `--config` or `FGA_*` environment variables.

#### Custom Headers

You can add custom HTTP headers to all requests sent to the API using the `--custom-headers` flag. Headers are specified in `<name>: <value>` format, and the flag can be repeated to add multiple headers.

##### Flag
```shell
--custom-headers "Header-Name: header-value"
```

##### Example
```shell
fga store list --custom-headers "X-Custom-Header: value1" --custom-headers "X-Request-ID: abc123"
```

##### Configuration

Custom headers can also be configured via the CLI environment variable or the configuration file:

| Name           | Flag                 | CLI                    | ~/.fga.yaml        |
|----------------|----------------------|------------------------|---------------------|
| Custom Headers | `--custom-headers`   | `FGA_CUSTOM_HEADERS`   | `custom-headers`    |

Example `~/.fga.yaml`:
```yaml
api-url: https://api.fga.example
store-id: 01H0H015178Y2V4CX10C2KGHF4
custom-headers:
  - "X-Custom-Header: value1"
  - "X-Request-ID: abc123"
```

### Commands

#### Stores
| Description                     | command  | parameters      | example                                                  |
|---------------------------------|----------|-----------------|----------------------------------------------------------|
| [Create a Store](#create-store) | `create` | `--name`        | `fga store create --name="FGA Demo Store"`               |
| [Import a Store](#import-store) | `import` | `--file`        | `fga store import --file store.fga.yaml`                 |
| [Export a Store](#export-store) | `export` | `--store-id`    | `fga store export --store-id=01H0H015178Y2V4CX10C2KGHF4` |
| [List Stores](#list-stores)     | `list`   | `--name`        | `fga store list --name="FGA Demo Store"`                 |
| [Get a Store](#get-store)       | `get`    | `--store-id`    | `fga store get --store-id=01H0H015178Y2V4CX10C2KGHF4`    |
| [Delete a Store](#delete-store) | `delete` | `--store-id`    | `fga store delete --store-id=01H0H015178Y2V4CX10C2KGHF4` |

##### Create Store

###### Command
fga store **create**

###### Parameters
* `--name`: Name of the store to be created. If the `model` parameter is specified, the model file name will be used as the default store name.
* `--model`: File with the authorization model. Can be in JSON, OpenFGA format, or fga.mod file (optional).
* `--format` : Authorization model input format. Can be "fga", "json", or "modular" (optional, defaults to the model file extension if present).

###### Example
`fga store create --name "FGA Demo Store"`

###### Response
```json
{
    "id": "01H0H015178Y2V4CX10C2KGHF4",
    "name": "FGA Demo Store",
    "created_at": "2023-05-19T16:10:07.637585677Z",
    "updated_at": "2023-05-19T16:10:07.637585677Z"
}
```

`fga store create --model Model.fga`

###### Response
```json
{
  "store": {
    "id":"01H6H9CNQRP2TVCFR7899XGNY8",
    "name":"Model",
    "created_at":"2023-07-29T16:58:28.984402Z",
    "updated_at":"2023-07-29T16:58:28.984402Z"
  },
  "model": {
    "authorization_model_id":"01H6H9CNQV36Y9WS1RJGRN8D06"
  }
}
```

To automatically set the created store id as an environment variable that will then be used by the CLI, you can use the following command:

```bash
export FGA_STORE_ID=$(fga store create --model model.fga | jq -r .store.id)
```
##### Import Store

###### Command
fga store **import**

###### Parameters
* `--file`: File containing the store. See [Store File Format](docs/STORE_FILE.md) for detailed documentation.
* `--store-id`: Specifies the store id to import into
* `--max-tuples-per-write`: Max tuples to send in a single write (optional, default=1)
* `--max-parallel-requests`: Max requests to send in parallel (optional, default=4)
* `--allow-external-files`: Allow `model_file`, `tuple_file` and `tuple_files` references in the store file to resolve outside the store file's directory (optional, default=false). Only enable this for store files you trust.

###### Example
`fga store import --file model.fga.yaml`

###### Response
```json
{}
```

##### Export Store

###### Command
fga store **export**

###### Parameters
* `--store-id`: Specifies the store to export
* `--output-file`: The file to output the store to (optional, writes to the terminal if omitted)
* `--model-id`: Specifies the model to export (optional, exports the latest model if omitted)
* `--max-tuples`: Specifies the max number of tuples to include in the output (optional, defaults to 100)

###### Example
`fga store export --store-id=01H0H015178Y2V4CX10C2KGHF4`

###### Response
```yaml
name: Test
model: |+
  model
    schema 1.1

  type user

  type group
    relations
      define member: [user]
      define moderator: [user]

tuples:
  - user: user:1
    relation: member
    object: group:admins
  - user: user:1
    relation: member
    object: group:employees
  - user: user:2
    relation: member
    object: group:employees
  - user: user:1
    relation: moderator
    object: group:employees
tests:
  - name: Tests
    check:
      - user: user:1
        object: group:admins
        assertions:
          member: true
      - user: user:2
        object: group:admins
        assertions:
          member: false
      - user: user:1
        object: group:employees
        assertions:
          member: true
          moderator: true
      - user: user:2
        object: group:employees
        assertions:
          member: true
          moderator: false
      # checks can also be defined for multiple users sharing the same expectation
      - object: group:employees
        users:
          - user:1
          - user:2
        assertions:
          member: true

      # checks can also target multiple objects with the same expectation
      - objects:
          - group:admins
          - group:employees
        user: user:1
        assertions:
          member: true
```

If using `output-file`, the response will be written to the specified file on disk. If the desired file already exists, you will be prompted to overwrite the file.

##### List Stores

###### Command
fga store **list**

###### Parameters
* `--max-pages`: Max number of pages to retrieve (default: 20)
* `--name`: Filter stores by exact name (substrings and regexes are not supported)

###### Example
`fga store list`

`fga store list --name="FGA Demo Store"`

###### Response
```json
{
  "stores": [{
    "id": "..",
    "name": "..",
    "created_at": "",
    "updated_at": "",
    "deleted_at": ""
  }, { .. }]
}
```

##### Get Store

###### Command
fga store **get**

###### Parameters
* `--store-id`: Specifies the store id to get

###### Example
`fga store get --store-id=01H0H015178Y2V4CX10C2KGHF4`

###### Response
```json
{
    "id": "01H0H015178Y2V4CX10C2KGHF4",
    "name": "FGA Demo Store",
    "created_at": "2023-05-19T16:10:07.637585677Z",
    "updated_at": "2023-05-19T16:10:07.637585677Z"
}
```

##### Delete Store

###### Command
fga store **delete**

###### Parameters
* `--store-id`: Specifies the store id to delete

###### Example
`fga store delete --store-id=01H0H015178Y2V4CX10C2KGHF4`

###### Response
```json
{}
```

#### Authorization Models

* `model`

| Description                                                                 | command     | parameters                 | example                                                                                     |
|-----------------------------------------------------------------------------|-------------|----------------------------|---------------------------------------------------------------------------------------------|
| [Read Authorization Models](#read-authorization-models)                     | `list`      | `--store-id`               | `fga model list --store-id=01H0H015178Y2V4CX10C2KGHF4`                                      |
| [Write Authorization Model ](#write-authorization-model)                    | `write`     | `--store-id`, `--file`     | `fga model write --store-id=01H0H015178Y2V4CX10C2KGHF4 --file model.fga`                    |
| [Read a Single Authorization Model](#read-a-single-authorization-model)     | `get`       | `--store-id`, `--model-id` | `fga model get --store-id=01H0H015178Y2V4CX10C2KGHF4 --model-id=01GXSA8YR785C4FYS3C0RTG7B1` |
| [Validate an Authorization Model](#validate-an-authorization-model)         | `validate`  | `--file`, `--format`, `--weighted-graph` | `fga model validate --file model.fga`                                                       |
| [Run Tests on an Authorization Model](#run-tests-on-an-authorization-model) | `test`      | `--tests`, `--verbose`, `--max-types-per-authorization-model` | `fga model test --tests "**/*.fga.yaml"`                                      |
| [Transform an Authorization Model](#transform-an-authorization-model)       | `transform` | `--file`, `--input-format` | `fga model transform --file model.json`                                                     |


##### Read Authorization Models

List all authorization models for a store, in descending order by creation date. The first model in the list is the latest one.

###### Command
fga model **list**

###### Parameters
* `--store-id`: Specifies the store id
* `--max-pages`: Max number of pages to retrieve (default: 20)
* `--field`: Fields to display. Choices are: id, created_at and model. Default are id, created_at.

###### Example
`fga model list --store-id=01H0H015178Y2V4CX10C2KGHF4`

###### Response
```json5
{
  "authorization_models": [
    {
      "id":"01H6H9XH1G5Q6DK6PFMGDZNH9S",
      "created_at":"2023-07-29T17:07:41Z"
    },
    {
      "id":"01H6H9PPR6C3P45R75X55ZFP46",
      "created_at":"2023-07-29T17:03:57Z"
    }
  ]
}
```

##### Write Authorization Model

###### Command
fga model **write**

###### Parameters
* `--store-id`: Specifies the store id
* `--file`: File containing the authorization model.
* `--format`: Authorization model input format. Can be "fga", "json", or "modular". Defaults to the file extension if provided (optional)

###### Example
* `fga model write --store-id=01H0H015178Y2V4CX10C2KGHF4 --file=model.fga`
* `fga model write --store-id=01H0H015178Y2V4CX10C2KGHF4 --file=fga.mod`
* `fga model write --store-id=01H0H015178Y2V4CX10C2KGHF4 '{"type_definitions": [ { "type": "user" }, { "type": "document", "relations": { "can_view": { "this": {} } }, "metadata": { "relations": { "can_view": { "directly_related_user_types": [ { "type": "user" } ] }}}} ], "schema_version": "1.1"}' --format json`

###### Response
```json5
{
  "authorization_model_id":"01GXSA8YR785C4FYS3C0RTG7B1"
}
```

##### Read a Single Authorization Model

###### Command
fga model **get**

###### Parameters
* `--store-id`: Specifies the store id
* `--model-id`: Specifies the model id
* `--format`: Authorization model output format. Can be "fga" or "json" (default fga).
* `--field`: Fields to display, choices are: `id`, `created_at`, `size` and `model`. Default is `model`.

###### Example
`fga model get --store-id=01H0H015178Y2V4CX10C2KGHF4 --model-id=01GXSA8YR785C4FYS3C0RTG7B1 --field size --field model --field id --field created_at`

###### Response
```python
# Model ID: 01GXSA8YR785C4FYS3C0RTG7B1
# Created At: 2023-04-11 23:26:34.759 +0000 UTC
# Size: 20.05 KB
model
  schema 1.1

type user

type document
  relations
    define can_view: [user]
```

In `json` format, the fields appear intermixed with the model.

`fga model get --store-id=01H0H015178Y2V4CX10C2KGHF4 --model-id=01GXSA8YR785C4FYS3C0RTG7B1 --field size --field model --field id --field created_at --format=json`

```json
{
  "id":"01GXSA8YR785C4FYS3C0RTG7B1",
  "created_at":"2023-04-11T23:26:34.759Z",
  "size_kb":20.05,
  "schema_version":"1.1",
  "type_definitions": [...]
}
```

##### Read the Latest Authorization Model

If `model-id` is not specified when using the `get` command, the latest authorization model will be returned.

###### Command
fga model **get**

###### Parameters
* `--store-id`: Specifies the store id

###### Example
`fga model get --store-id=01H0H015178Y2V4CX10C2KGHF4`

###### Response
```python
model
  schema 1.1

type user

type document
  relations
    define can_view: [user]
```

##### Validate an Authorization Model

###### Command
fga model **validate**

###### Parameters
* `--file`: File containing the authorization model.
* `--format`: Authorization model input format. Can be "fga", "json", or "modular". Defaults to the file extension if provided (optional)
* `--weighted-graph`: Validate that the model is compatible with [weighted-graph optimizations](https://openfga.dev/blog/weighted-graph-upcoming-changes) (optional, default=false).

###### Example
`fga model validate --file model.json`

`fga model validate --file model.fga --weighted-graph`

With `--weighted-graph`, the command skips normal type-system validation and instead attempts to build the [weighted graph](https://openfga.dev/blog/weighted-graph-upcoming-changes). The JSON response reports `is_valid: true` if the graph builds successfully, or `is_valid: false` with an `error` explaining the failure. A failed validation exits with a non-zero status. A model can pass normal validation but be incompatible with weighted-graph optimizations.

When the input parses successfully, the JSON response includes `size_kb`, the protobuf-serialized size of the model in KB. If the input cannot be parsed, the command exits with an error and does not emit a JSON response.

###### JSON Response
* Valid model with an ID
```json5
{"id":"01GPGWB8R33HWXS3KK6YG4ETGH","created_at":"2023-01-11T16:59:22Z","is_valid":true,"size_kb":0.05}
```
* Valid model without an ID
```json5
{"is_valid":true,"size_kb":0.05}
```
* Invalid model with an ID
```json5
{"id":"01GPGTVEH5NYTQ19RYFQKE0Q4Z","created_at":"2023-01-11T16:33:15Z","is_valid":false,"error":"invalid schema version","size_kb":0.05}
```
* Invalid model without an ID
```json5
{"is_valid":false,"error":"the relation type 'employee' on 'member' in object type 'group' is not valid","size_kb":0.05}
```

##### Run Tests on an Authorization Model

Given a model, and a set of tests (tuples, check and list objects requests, and expected results) report back on any tests that do not return the same results as expected.

###### Command
fga model **test**

###### Parameters

* `--tests`: Name of the tests file, or a glob pattern to multiple files (for example `"tests/*.fga.yaml"`,  or `"**/*.fga.yaml"`). Each file must be in yaml format.  See [Store File Format](docs/STORE_FILE.md) for detailed documentation.
* `--verbose`: Outputs the results in JSON
* `--max-types-per-authorization-model`: Max allowed number of type definitions per authorization model (default: 100). Increase this when testing models with more than 100 type definitions.
* `--allow-external-files`: Allow `model_file`, `tuple_file` and `tuple_files` references in the test file to resolve outside the test file's directory (optional, default=false). Only enable this for test files you trust.

If a model is provided, the test will run in a built-in OpenFGA instance (you do not need a separate server). Otherwise, the test will be run against the configured store of your OpenFGA instance. When running against a remote instance, the tuples will be sent as contextual tuples, and will have to abide by the OpenFGA server limits (20 contextual tuples per request).

The tests file should be in yaml and have the following format:

```yaml
---
name: Store Name # store name, optional
# model_file: ./model.fga # a global model that would apply to all tests, optional
# model can be used instead of model_file, optional
model: |
  model
    schema 1.1
  type user
  type folder
    relations
      define owner: [user]
      define parent: [folder]
      define can_view: owner or can_view from parent
      define can_write: owner or can_write from parent
      define can_share: owner

# You can use `tuples`, `tuple_file`, and `tuple_files` together or individually to provide global tuples for all tests.
# Example using a single tuple file:
# tuple_file: ./tuples.yaml
# Example using multiple tuple files:
# tuple_files:
#   - ./model_tuples_2.yaml
#   - ./model_tuples_3.yaml
tuples: # global tuples that would apply to all tests, optional
  - user: folder:1
    relation: parent
    object: folder:2
tests: # required
  - name: test-1
    description: testing that the model works # optional
    # tuple_file: ./tuples.json # tuples that would apply per test
    tuples:
      - user: user:anne
        relation: owner
        object: folder:1
    check: # a set of checks to run
      - user: user:anne
        object: folder:1
        assertions:
          # a set of expected results for each relation
          can_view: true
          can_write: true
          can_share: false
      # checks can group multiple users that share the same expected results
      - object: folder:2
        users:
          - user:beth
          - user:carl
        assertions:
          can_view: false
      # checks can group multiple objects that share the same expected results
      - objects:
          - folder:1
          - folder:2
        user: user:beth
        assertions:
          can_write: false
      # either "user" or "users" may be provided, but not both
      # either "object" or "objects" may be provided, but not both
    list_objects: # a set of list objects to run
      - user: user:anne
        type: folder
        assertions:
          # a set of expected results for each relation
          can_view:
            - folder:1
            - folder:2
          can_write:
            - folder:1
            - folder:2
  - name: test-2
    description: another test
    tuples:
      - user: user:anne
        relation: owner
        object: folder:1
    check:
      - user: user:anne
        object: folder:1
        assertions:
          # a set of expected results for each relation
          can_view: true
    list_objects:
      - user: user:anne
        type: folder
        assertions:
          # a set of expected results for each relation
          can_view:
            - folder:1
            - folder:2
```

###### Example
`fga model test --tests "tests/*.fga.yaml"`

For more examples of `.fga.yaml` files, check our [Store File Format documentation](docs/STORE_FILE.md) and the [sample-stores repository](https://github.com/openfga/sample-stores/).

###### Response

```shell
(FAILING) test-1: Checks (2/3 passing) | ListObjects (2/2 passing)
ⅹ Check(user=user:anne,relation=can_share,object=folder:1): expected=false, got=true
---
# Test Summary #
Tests 1/2 passing
Checks 3/4 passing
ListObjects 3/3 passing
```

##### Transform an Authorization Model

The **transform** command lets you convert between different authorization model formats (`.fga`, `.json`, `.mod`).

###### Command
fga model **transform**

###### Parameters
* `--file`: File containing the authorization model
* `--input-format`: Authorization model input format. Can be "fga", "json", or "modular". Defaults to the file extension if provided (optional)
* `--output-format`: Authorization model output format. Can be "fga" or "json". If not specified, it will default to `fga` if the input format is `json` and to `json` otherwise (optional)


###### Example
`fga model transform --file model.json`

###### Response
```python
model
  schema 1.1

type user

type document
  relations
    define can_view: [user]
```

#### Relationship Tuples

* `tuple`

| Description                                                                       | command   | parameters                                                      | example                                                                                                           |
|-----------------------------------------------------------------------------------|-----------|-----------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------|
| [Write Relationship Tuples](#write-relationship-tuples)                           | `write`   | `--store-id`, `--model-id` `--file` `--on-duplicate`            | `fga tuple write user:anne can_view document:roadmap --store-id=01H0H015178Y2V4CX10C2KGHF4`        |
| [Delete Relationship Tuples](#delete-relationship-tuples)                         | `delete`  | `--store-id`, `--model-id` `--file` `--on-missing`              | `fga tuple delete user:anne can_view document:roadmap --store-id=01H0H015178Y2V4CX10C2KGHF4`                                                          |
| [Read Relationship Tuples](#read-relationship-tuples)                             | `read`    | `--store-id`                                                    | `fga tuple read --store-id=01H0H015178Y2V4CX10C2KGHF4`                      |
| [Read Relationship Tuple Changes (Watch)](#read-relationship-tuple-changes-watch) | `changes` | `--store-id`, `--type`, `--start-time`, `--continuation-token`, | `fga tuple changes --store-id=01H0H015178Y2V4CX10C2KGHF4 --type=document --start-time=2022-01-01T00:00:00Z --continuation-token=M3w=`                   |

##### Write Relationship Tuples

###### Command
fga tuple **write** <user> <relation> <object> --store-id=<store-id>

###### Parameters
* `<user>`: User
* `<relation>`: Relation
* `<object>`: Object
* `--condition-name`: Condition name (optional)
* `--condition-context`: Condition context (optional)
* `--condition-expression`: Dynamic condition CEL expression (optional, mutually exclusive with `--condition-name`/`--condition-context`)
* `--condition-parameters`: Dynamic condition parameter types, as a JSON object with at least one parameter (requires `--condition-expression`)
* `--store-id`: Specifies the store id
* `--model-id`: Specifies the model id to target (optional)
* `--file`: Specifies the file name, `json`, `jsonl`, `yaml` and `csv` files are supported
* `--max-tuples-per-write`: Max tuples to send in a single write (optional, default=1, or 40 if `--max-rps` is set and this flag is omitted)
* `--max-parallel-requests`: Max requests to send in parallel (optional, default=4, or `max-rps/5` if `--max-rps` is set and this flag is omitted)
* `--hide-imported-tuples`: When importing from a file, do not output successfully imported tuples in the command output (optional, default=false)
* `--max-rps`: Max requests per second. When set, the CLI will ramp up requests from 1 RPS to the set value. If `--rampup-period-in-sec` is omitted it defaults to `max-rps*2`.
* `--rampup-period-in-sec`: Time in seconds to wait between each batch of tuples when ramping up. Only used if `--max-rps` is set.
* `--on-duplicate`: Behavior when a tuple to be written already exists. Options are:
  * `ignore`: Skip the tuple and do not return an error. Default when importing via a file.
  * `error`: Return an error for the tuple. Default when writing a single tuple via arguments.
* All integer parameters must be greater than zero when provided.

###### Example (with arguments)
- `fga tuple write --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne can_view document:roadmap`
- `fga tuple write --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne can_view document:roadmap --condition-name inOffice --condition-context '{"office_ip":"10.0.1.10"}'`
- `fga tuple write --store-id=01H0H015178Y2V4CX10C2KGHF4 agent:alice-claude can_call tool:slack_send_message --condition-expression "channel_name == '#product-announcements'" --condition-parameters '{"channel_name":"string"}'`
- `fga tuple write --store-id=01H0H015178Y2V4CX10C2KGHF4 --model-id=01GXSA8YR785C4FYS3C0RTG7B1 --file tuples.json`
- `fga tuple write --store-id=01H0H015178Y2V4CX10C2KGHF4 --file tuples.csv --max-rps 10`
- `fga tuple write --store-id=01H0H015178Y2V4CX10C2KGHF4 --file tuples.csv --on-duplicate ignore`

###### Response
```json5
{
  "successful": [
    {
      "object":"document:roadmap",
      "relation":"writer",
      "user":"user:annie"
    }
  ],
}
```

###### Example (with file)
`fga tuple write --store-id=01H0H015178Y2V4CX10C2KGHF4 --file tuples.json`

If using a `csv` file, the format should be:

```csv
user_type,user_id,user_relation,relation,object_type,object_id,condition_name,condition_context
folder,product,,parent,folder,product-2021,inOfficeIP,"{""ip_addr"":""10.0.0.1""}"
```


If using a `yaml` file, the format should be:

```yaml
- user: folder:5
  relation: parent
  object: folder:product-2021
- user: folder:product-2021
  relation: parent
  object: folder:product-2021Q1
```

If using a `jsonl` file, the format should be:

```jsonl
{"user": "user:anne", "relation": "owner", "object": "folder:product"}
{"user": "folder:product", "relation": "parent", "object": "folder:product-2021", "condition": {"name": "inOfficeIP", "context": {"ip_addr": "10.0.0.1"}}}
{"user": "user:beth", "relation": "viewer", "object": "folder:product-2021"}
```

If using a `json` file, the format should be:

```json
[
  {
    "user": "user:anne",
    "relation": "owner",
    "object": "folder:product"
  },
  {
    "user": "folder:product",
    "relation": "parent",
    "object": "folder:product-2021"
  },
  {
    "user": "user:beth",
    "relation": "viewer",
    "object": "folder:product-2021"
  }
]
```

###### Response
```json5
{
  "successful": [
    {
      "object":"document:roadmap",
      "relation":"writer",
      "user":"user:annie"
    }
  ],
  "failed": [
    {
      "tuple_key": {
        "object":"document:roadmap",
        "relation":"writer",
        "user":"carl"
      },
      "reason":"Write validation error ..."
    }
  ],
  "failed_count": 1,
  "successful_count": 1,
  "total_count": 2
}
```

###### Response with `--hide-imported-tuples`
```json5
{
  "failed": [
    {
      "tuple_key": {
        "object":"document:roadmap",
        "relation":"writer",
        "user":"carl"
      },
      "reason":"Write validation error ..."
    }
  ],
  "failed_count": 1,
  "successful_count": 1,
  "total_count": 2
}
```

In some cases you could want to retry failed tuples (e.g. network connectivity error). To achieve that, you can direct the output to a file:

`fga tuple write --file tuples.json' --hide-imported-tuples > results.json`

Then, process the file with `jq` to convert it to format that you can send the CLI again:

`jq -c '[.failed[] | {user: .tuple_key.user, relation: .tuple_key.relation, object: .tuple_key.object}]' result.json > failed_tuples.json`

`fga tuple write --file failed_tuples.json' --hide-imported-tuples `

##### Delete Relationship Tuples

###### Command
fga tuple **delete** <user> <relation> <object> --store-id=<store-id>

###### Parameters
* `<user>`: User
* `<relation>`: Relation
* `<object>`: Object
* `--store-id`: Specifies the store id
* `--model-id`: Specifies the model id to target (optional)
* `--file`: Specifies the file name, `yaml`, `json`, and `jsonl` files are supported
* `--max-tuples-per-write`: Max tuples to send in a single write (optional, default=1)
* `--max-parallel-requests`: Max requests to send in parallel (optional, default=4)
* `--on-missing`: Behavior when a tuple to be deleted does not exist. Options are:
  * `ignore`: Skip the tuple and do not return an error. Default when importing via a file.
  * `error`: Return an error for the tuple. Default when deleting a single tuple via arguments.

###### Example (with arguments)
- `fga tuple delete --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne can_view document:roadmap`
- `fga tuple delete --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne can_view document:roadmap --on-missing ignore`

###### Response
```json5
{}
```

###### Example (with file)
`fga tuple delete --store-id=01H0H015178Y2V4CX10C2KGHF4 --file tuples.json`

###### Response
```json5
{
  "successful": [
    {
      "object":"document:roadmap",
      "relation":"writer",
      "user":"user:annie"
    }
  ],
  "failed": [
    {
      "tuple_key": {
        "object":"document:roadmap",
        "relation":"writer",
        "user":"carl"
      },
      "reason":"Write validation error ..."
    }
  ]
}
```

If you want to delete all the tuples in a store, you can use the following code:

```
fga tuple read --output-format=simple-json --max-pages=0 > tuples.json
fga tuple delete --file tuples.json
```

##### Read Relationship Tuples

###### Command
fga tuple **read** [--user=<user>] [--relation=<relation>] [--object=<object>]  --store-id=<store-id>

###### Parameters
* `--store-id`: Specifies the store id
* `--user`: User
* `--relation`: Relation
* `--object`: Object
* `--max-pages`: Max number of pages to get. Set to 0 to get all pages. (default 20)
* `--page-size`: Number of tuples to return per page. Defaults to 100 when max-pages=0, or 50 otherwise. Max is 100.
* `--output-format`: Can be `csv`, `yaml`, `json` or `simple-json`. Use `simple-json` for a simpler json format that can be piped to the write and delete commands
* `--output-file`: Write the output to this file instead of stdout, using the selected `--output-format`. An existing file is overwritten and keeps its permissions; new files are created with `0600`

###### Example
`fga tuple read --store-id=01H0H015178Y2V4CX10C2KGHF4 --user user:anne --relation can_view --object document:roadmap`

###### Response
```json5
{
  "tuples": [
    {
      "key": {
        "object": "document:roadmap",
        "relation": "can_view",
        "user": "user:anne"
      },
      "timestamp": "2023-07-06T15:12:55.080666875Z"
    }
  ]
}
```
###### Response (--output-format=simple-json)
```json5
[
  {
    "object": "document:roadmap",
    "relation": "can_view",
    "user": "user:anne"
  }
]
```


If you want to transform this output in a way that can be then imported using the `fga tuple write` you can run

```
fga tuple read --output-format=simple-json --max-pages 0 > tuples.json
fga tuple write --file tuples.json
```

##### Read Relationship Tuple Changes (Watch)

###### Command
fga tuple **changes** --type <type> --store-id=<store-id>

###### Parameters
* `--store-id`: Specifies the store id
* `--type`: Restrict to a specific type (optional)
* `--start-time`: Return changes since a specified time (optional)
* `--max-pages`: Max number of pages to retrieve (default: 20)
* `--continuation-token`: Continuation token to start changes from

###### Example
`fga tuple changes --store-id=01H0H015178Y2V4CX10C2KGHF4 --type=document --continuation-token=M3w=`

###### Response
```json5
{
  "changes": [
    {
      "operation": "TUPLE_OPERATION_WRITE",
      "timestamp": "2023-07-06T15:12:40.294950382Z",
      "tuple_key": {
        "object": "document:roadmap",
        "relation": "can_view",
        "user": "user:anne"
      }
    }
  ],
  "continuation_token":"NHw="
}
```

#### Relationship Queries

- `query`

| Description                       | command          | parameters                 | example                                                                                     |
|-----------------------------------|------------------|----------------------------|---------------------------------------------------------------------------------------------|
| [Check](#check)                   | `check`          | `--store-id`, `--model-id` | `fga query check --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne can_view document:roadmap` |
| [List Objects](#list-objects)     | `list-objects`   | `--store-id`, `--model-id` | `fga query list-objects --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne can_view document`  |
| [List Relations](#list-relations) | `list-relations` | `--store-id`, `--model-id` | `fga query list-relations --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne document`         |
| [Expand](#expand)                 | `expand`         | `--store-id`, `--model-id` | `fga query expand --store-id=01H0H015178Y2V4CX10C2KGHF4 can_view document:roadmap`          |

##### Check

###### Command
fga query **check** <user> <relation> <object> [--condition] [--contextual-tuple "\<user\> \<relation\> \<object\>"]* --store-id=<store-id> [--model-id=<model-id>]

###### Parameters
* `--store-id`: Specifies the store id
* `--model-id`: Specifies the model id to target (optional)
* `--contextual-tuple`: Contextual tuples (optional)
* `--context`: Condition context (optional)
* `--consistency`: Consistency preference (optional)

###### Example
- `fga query check --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne can_view document:roadmap --contextual-tuple "user:anne can_view folder:product" --contextual-tuple "folder:product parent document:roadmap"`
- `fga query check --store-id="01H4P8Z95KTXXEP6Z03T75Q984" user:anne can_view document:roadmap --context '{"ip_address":"127.0.0.1"}' --consistency="HIGHER_CONSISTENCY"`


###### Response
```json5
{
    "allowed": true,
}
```

##### List Objects

###### Command
fga query **list-objects** <user> <relation> <object_type> [--contextual-tuple "<user> <relation> <object>"]* --store-id=<store-id> [--model-id=<model-id>]

###### Parameters
* `--store-id`: Specifies the store id
* `--model-id`: Specifies the model id to target (optional)
* `--contextual-tuple`: Contextual tuples (optional) (can be multiple)
* `--context`: Condition context (optional)
* `--consistency`: Consistency preference (optional)

###### Example
- `fga query list-objects --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne can_view document --contextual-tuple "user:anne can_view folder:product" --contextual-tuple "folder:product parent document:roadmap"`
- `fga query list-objects --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne can_view document --context '{"ip_address":"127.0.0.1"} --consistency="HIGHER_CONSISTENCY"`

###### Response
```json5
{
    "objects": [
      "document:roadmap",
      "document:budget"
    ],
}
```

##### List Relations

###### Command
fga query **list-relations** <user> <object> [--relation <relation>]* [--contextual-tuple "<user> <relation> <object>"]* --store-id=<store-id> [--model-id=<model-id>]

###### Parameters
* `--store-id`: Specifies the store id
* `--model-id`: Specifies the model id to target (optional)
* `--contextual-tuple`: Contextual tuples (optional) (can be multiple)
* `--context`: Condition context (optional)
* `--consistency`: Consistency preference (optional)

###### Example
- `fga query list-relations --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne document:roadmap --relation can_view`
- `fga query list-relations --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne document:roadmap --relation can_view --contextual-tuple "user:anne can_view folder:product"`
- `fga query list-relations --store-id=01H0H015178Y2V4CX10C2KGHF4 user:anne document:roadmap --relation can_view --context '{"ip_address":"127.0.0.1"} --consistency="HIGHER_CONSISTENCY"`

###### Response
```json5
{
    "relations": [
      "can_view"
    ],
}
```

##### Expand

###### Command
fga query **expand** <relation> <object> --store-id=<store-id> [--model-id=<model-id>]

###### Parameters
* `--store-id`: Specifies the store id
* `--model-id`: Specifies the model id to target (optional)
* `--consistency`: Consistency preference (optional)

###### Example
`fga query expand --store-id=01H0H015178Y2V4CX10C2KGHF4 can_view document:roadmap`

###### Response
```json5
{
  "tree": {
    "root": {
      "name": "repo:openfga/openfga#reader",
      "union": {
        "nodes": [{
          "leaf": {
            "users": {
              "users": ["user:anne"]
            }
          },
          "name": "repo:openfga/openfga#reader"
        }]
      }
    }
  }
}
```

##### List Users

###### Command
fga query **list-users** --object <object> --relation <relation> --user-filter <user-filter> [--contextual-tuple "<user> <relation> <object>"]* --store-id=<store-id> [--model-id=<model-id>]

###### Parameters
* `--store-id`: Specifies the store id
* `--object`: Specifies the object to list users for
* `--relation`: Specifies the relation to search on
* `--user-filter`: Specifies the type or userset to filter with
* `--model-id`: Specifies the model id to target (optional)
* `--contextual-tuple`: Contextual tuples (optional) (can be multiple)
* `--context`: Condition context (optional)
* `--consistency`: Consistency preference (optional)

###### Example
- `fga query list-users --store-id=01H0H015178Y2V4CX10C2KGHF4 --object document:roadmap --relation can_view --user-filter user`
- `fga query list-users --store-id=01H0H015178Y2V4CX10C2KGHF4 --object document:roadmap --relation can_view --user-filter user --contextual-tuple "user:anne can_view folder:product"`
- `fga query list-users --store-id=01H0H015178Y2V4CX10C2KGHF4 --object document:roadmap --relation can_view --user-filter group#member --context '{"ip_address":"127.0.0.1"} --consistency="HIGHER_CONSISTENCY"`

###### Response
```json5
{
    {
      "users": [
        {
          "object": {
            "type": "user",
            "id": "anne"
          }
        }
      ]
    }
}
```

#### Mapping

Tooling for authoring, validating, testing, evaluating, and applying JSON→tuple mapping files. Most commands run offline; `sync` requires store credentials.

For a step-by-step guide to backfilling existing data, checking a store for drift, and testing mapping files, see [Mapping files: backfill, drift checks and testing](docs/MAPPING_USE_CASES.md).

- `mapping`

| Description                                       | command    | parameters                                        | example                                                     |
|---------------------------------------------------|------------|---------------------------------------------------|-------------------------------------------------------------|
| [Scaffold a mapping file](#init-mapping)          | `init`     | `[mapping.yaml]`, `--minimal`, `--force`          | `fga mapping init`                                          |
| [Validate a mapping file](#validate-mapping)      | `validate` | `--format`, `--model-file`, `--verbose`           | `fga mapping validate mapping.yaml`                         |
| [Run embedded tests](#test-mapping)               | `test`     | `--format`, `--run`, `--fail-fast`, `--output-file`, `--verbose`, `--no-color` | `fga mapping test mapping.yaml` |
| [Sync to store](#sync-mapping)                    | `sync`     | `--store-id`, `--model-id`, `--input`, `--dry-run`, `--continue-on-error`, `--quiet` | `fga mapping sync mapping.yaml --store-id $FGA_STORE_ID < events.jsonl` |

##### Validate Mapping

###### Command
fga mapping **validate** [mapping-file]

The mapping file is optional: omit it in an interactive terminal to choose one from a `.yaml`/`.yml` file picker.

###### Parameters
* `--format`: Output format — `text` (default) or `json`
* `--model-file`: Path to an FGA authorization model file (DSL, JSON, or modular). When provided, every tuple template is checked against the model.
* `--verbose`: Show per-rule validation status (text format only)

###### Example
`fga mapping validate mapping.yaml`

`fga mapping validate --format json --model-file model.fga mapping.yaml`

###### Response
```
mapping is valid (2 rules)
```

With `--verbose`:
```
  ✓ add-member
  ✓ add-admin
mapping is valid (2 rules)
```

JSON response:
```json
{"valid":true,"rule_count":2,"rules":["add-member","add-admin"]}
```

##### Test Mapping

###### Command
fga mapping **test** [mapping-file]

The mapping file is optional: omit it in an interactive terminal to choose one from a `.yaml`/`.yml` file picker.

###### Parameters
* `--format`: Output format — `text` (default), `json`, or `junit`
* `--run`: Run only tests whose name contains this substring (case-sensitive)
* `--fail-fast`: Stop after the first failing test
* `--output-file` / `-o`: Write output to a file instead of stdout
* `--verbose`: Show rule trace and tuple details for each test (text: full trace and tuples; junit: trace in `<system-out>`)
* `--no-color`: Disable color in text output

###### Example
`fga mapping test mapping.yaml`

`fga mapping test --format junit --output-file results.xml mapping.yaml`

###### Response
```
PASS  admin gets member and admin (3ms)
PASS  regular user only gets member (2ms)
2 passed, 0 failed (5ms)
```

##### Init Mapping

###### Command
fga mapping **init** [mapping.yaml]

###### Parameters
* `[mapping.yaml]`: Output file path (optional, defaults to `mapping.yaml`)
* `--minimal`: Emit a skeleton file without the example test block
* `--force`: Overwrite an existing file without prompting

###### Example
`fga mapping init`

`fga mapping init --minimal my-mapping.yaml`

###### Response
```
Created mapping.yaml
```

##### Evaluate Mapping

###### Command
fga mapping **evaluate** [mapping-file]

Reads JSONL (one JSON object per line) from stdin (or `--input`) and emits tuple operations as JSONL (default) or a JSON batch. Runs entirely offline. Rules using `tuple_filters` cannot be expanded without a store; they are reported as warnings on stderr, or under `tuple_filter_operations` with `--format json`.

The mapping file is optional: omit it in an interactive terminal to choose one from a `.yaml`/`.yml` file picker.

> `fga mapping run` is a deprecated alias for `fga mapping evaluate` and will be removed in a future release.

###### Parameters
* `--input`: Path to a JSONL input file, one JSON object per line (default: stdin)
* `--format`: Output format — `jsonl` (default) or `json`
* `--writes-only`: Emit only write-action tuples in `ClientTupleKey` format, consumable directly by `fga tuple write --file`
* `--aggregate`: Buffer all records and collapse them (dedup tuples and filters, detect write/delete conflicts) before emitting
* `--continue-on-error`: Skip input records that fail to parse or evaluate (warn to stderr) and exit non-zero if any were skipped
* `--interactive` / `-i`: Explore the mapping in a terminal loop — type or paste a JSON document and see the tuple operations it produces. The document is evaluated as soon as it forms a complete JSON value, so a single-line object is evaluated on Enter and a multi-line one when its closing brace is typed. Supports line editing (arrow keys, history). Requires an interactive terminal (both stdin and stdout must be a TTY) and cannot be combined with `--input`, `--writes-only`, `--format`, `--aggregate`, or `--continue-on-error`.

###### Example
`echo '{"id":"anne","org":"acme"}' | fga mapping evaluate mapping.yaml`

`fga mapping evaluate --writes-only mapping.yaml --input event.json > out.jsonl && fga tuple write --store-id $FGA_STORE_ID --file out.jsonl`

###### Response
```json
{"op":"write","user":"user:anne","relation":"member","object":"org:acme"}
```

###### Interactive mode
In a terminal, `-i` starts an explorer loop. Type or paste a JSON document and the resulting tuple operations are printed as an aligned table. The document is evaluated as soon as it parses as complete JSON — a single-line object on Enter, a multi-line one when its closing brace is typed. While more input is expected the prompt shows `...` and a one-time hint notes that the document is not yet valid JSON; pressing Enter on a blank line evaluates whatever is buffered. Invalid JSON is reported with the line, column, and a caret under the offending character. A rule with `tuple_filters` cannot be resolved offline, so its filter conditions are shown as `filter:patch` or `filter:delete` rows (the action distinguishes how the store is reconciled), with the desired-state tuples it reconciles toward shown as indented `desired` rows (they drive a read-diff-write against a store rather than being written directly). Filter fields left unset match any value and render as `*`, and a conditioned tuple shows its condition name and rendered context in brackets. Line editing (arrow keys, history) is available. Available commands: `:reload` re-reads and recompiles the mapping from disk, `:trace on|off` toggles the per-rule trace, and `:quit` exits.

```
$ fga mapping evaluate mapping.yaml -i
mapping loaded: 2 rules. Type or paste a JSON document; it is evaluated once complete.  commands: :reload  :trace on|off  :quit

> {"id":"anne","org":"acme"}
  write   user:anne   member   org:acme
> {"id": bob}
Error: invalid JSON at line 1, column 8: invalid character 'b' looking for beginning of value
  {"id": bob}
         ^
> {"id":"anne","org":"acme"}
  filter:patch   user:anne   *        org:acme
    desired      user:anne   viewer   org:acme
> :quit
```

##### Sync Mapping

###### Command
fga mapping **sync** [mapping-file]

Reads JSONL from stdin (or `--input`) and evaluates each record against the mapping file, then applies the resulting tuple writes and deletes to the store. Rules using `tuple_filters` read current store state, diff against desired state, and derive the minimal write/delete set before applying. Deletes are issued before writes so that a condition change on the same user–relation–object (delete old + write new) lands correctly.

The mapping file is optional: omit it in an interactive terminal to choose one from a `.yaml`/`.yml` file picker.

###### Parameters
* `--store-id` (required): Store ID
* `--model-id`: Authorization Model ID
* `--input`: Path to a JSONL input file, one JSON object per line (default: stdin)
* `--dry-run`: Read the store and print planned operations to stdout as JSONL instead of writing them. Suppressed at an interactive terminal where the output would be unreadable.
* `--continue-on-error`: Skip records that fail to evaluate or apply (shown on stderr) and exit non-zero if any were skipped
* `--quiet`: Suppress progress output; only errors are written to stderr

###### Example
`echo '{"id":"anne","org":"acme"}' | fga mapping sync mapping.yaml --store-id $FGA_STORE_ID`

`fga mapping sync mapping.yaml --input events.jsonl --store-id $FGA_STORE_ID --dry-run > planned.jsonl`

`fga mapping sync mapping.yaml --store-id $FGA_STORE_ID --continue-on-error < events.jsonl`

###### Response

Progress is shown on stderr as a single updating line (or once per second when not a terminal):
```
15:04:05  ✓  +12 -3  10 records
```
With `--quiet`, only errors appear on stderr.

`--dry-run` (with stdout redirected) emits planned operations as JSONL:
```json
{"op":"write","user":"user:anne","relation":"member","object":"org:acme"}
{"op":"delete","user":"user:bob","relation":"member","object":"org:acme"}
```

#### API Requests

| Description                                      | command | parameters                                              | example                                                     |
|--------------------------------------------------|---------|---------------------------------------------------------|-------------------------------------------------------------|
| [Send a Request to the API](#api)                | `api`   | `--store-id`, `--data`, `--query`, `--stream`           | `fga api "stores/{store_id}" --store-id=01H0H015178Y2V4CX10C2KGHF4` |

##### API

Send a request to any endpoint of the [OpenFGA API](https://openfga.dev/api/service), including the ones that have no command of their own. The request uses the same API URL, credentials and custom headers as the other commands.

###### Command
fga **api** [method] <path> [--data <json|@file|@->] [--query <key>=<value>]* [--stream] [--store-id=<store-id>]

###### Parameters
* `method`: HTTP method (optional, default=`POST` if there is a request body, `GET` otherwise)
* `path`: Path relative to `--api-url`, with or without the leading `/`. `{store_id}` is replaced with the store id
* `--store-id`: Specifies the store id. Required if the path has `{store_id}`
* `--data`, `-d`: JSON request body. Use `@file` to read it from a file, or `@-` to read it from standard input. Without this flag, the body is read from standard input when it is piped and the method is not `GET`. A script that keeps its standard input open must give the method, as in `fga api get stores` (optional)
* `--query`, `-q`: Query parameter (optional) (can be multiple)
* `--stream`: For streaming endpoints. Prints each result as it arrives, as one JSON object per line (optional)

###### Example
- `fga api stores --query page_size=10`
- `fga api "stores/{store_id}/batch-check" --store-id=01H0H015178Y2V4CX10C2KGHF4 --data @checks.json`
- `echo '{"name":"FGA Demo Store"}' | fga api stores`
- `fga api delete "stores/{store_id}" --store-id=01H0H015178Y2V4CX10C2KGHF4`
- `fga api "stores/{store_id}/streamed-list-objects" --store-id=01H0H015178Y2V4CX10C2KGHF4 --stream --data '{"type":"document","relation":"can_view","user":"user:anne"}'`

###### Response
The body of the API response. With `--stream`:
```json
{"object":"document:roadmap"}
{"object":"document:budget"}
```

If the API returns an error, the command prints the status and the body of the response to standard error, and exits with a non-zero code. If a stream fails, the results that came before the error are still printed.

## Contributing

See [CONTRIBUTING](https://github.com/openfga/.github/blob/main/CONTRIBUTING.md).

## Author

[OpenFGA](https://github.com/openfga)

## License

This project is licensed under the Apache-2.0 license. See the [LICENSE](https://github.com/openfga/cli/blob/main/LICENSE) file for more info.
