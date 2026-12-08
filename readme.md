# Terraform Provider: ARIN

Terraform and OpenTofu provider for ARIN RPKI objects (ROAs and ASPAs) and IRR
objects (route, aut-num, as-set, route-set). The provider uses the
[ARIN RPKI RESTful API](https://www.arin.net/resources/manage/rpki/rpki-restful/)
and the
[IRR RESTful API](https://www.arin.net/resources/manage/irr/irr-restful/).

Resources: `arin_roa`, `arin_aspa`, `arin_irr_route`, `arin_irr_aut_num`,
`arin_irr_as_set`, `arin_irr_route_set`, `arin_net` (import and update only),
`arin_delegation` (update only). Data sources: `arin_roas`, `arin_aspas`,
`arin_irr_routes`, `arin_irr_aut_nums`, `arin_irr_as_sets`,
`arin_irr_route_sets`, `arin_net`, `arin_delegation`, `arin_org`, `arin_poc`.
See `examples/main.tf` for usage.

## Install

From the Terraform Registry:

```hcl
terraform {
  required_providers {
    arin = {
      source = "stepbrobd/arin"
    }
  }
}
```

For local development, build the provider with Nix:

```sh
nix build
```

Configure `dev_overrides` in `~/.terraformrc` (or `~/.tofurc`):

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/stepbrobd/arin" = "/path/to/repo/result/bin"
  }
  direct {}
}
```

## Configuration

- `api_key`: ARIN API key. Falls back to the `ARIN_API_KEY` environment
  variable. Generate a key in ARIN Online under Settings, Security Info, Manage
  API Keys.
- `org_handle`: ARIN organization whose RPKI objects the provider manages. Use
  provider aliases for multiple organizations.
- `base_url`: defaults to `https://reg.arin.net`. Set it to
  `https://reg.ote.arin.net` for OT&E. ARIN copies production data, including
  API keys, to OT&E around the first Monday of each month. Individual IRR
  objects can be read in OT&E, but the organization-level listings are
  unavailable. The corresponding IRR data sources return empty results.

## Development

```sh
nix develop
go test ./...

# acceptance tests against the in-memory fake using OpenTofu
# the dev shell sets TF_ACC_TERRAFORM_PATH and TF_ACC_PROVIDER_HOST
TF_ACC=1 go test ./provider/ -v
```

The provider updates a ROA by deleting and recreating it in a single atomic
transaction. ARIN assigns the new ROA a different `roa_handle`. By default,
deleting an `auto_link` ROA also deletes its IRR route objects. If an update
leaves `auto_link` enabled, keeps the same origin AS, and only adds prefixes,
the provider requests that ARIN retain the existing route objects. ARIN then
links them to the new ROA. For other updates and on destroy, ARIN deletes the
route objects with the old ROA.

`arin_irr_route` rejects IRR route objects linked to an `auto_link` ROA. Manage
these objects through the ROA.

## Intentional exclusions

The provider creates, updates, and deletes RPKI and IRR objects owned by the
organization using synchronous, reversible API operations. NETs and delegations
must already exist and be imported. `arin_net` updates the net name and public
comments (which can contain an RFC 9092 geofeed URL), and `arin_delegation`
updates nameservers and DS records. Operations that require an ARIN ticket or
affect the registry beyond the organization are excluded. Data sources provide
read-only access where available.

- Org and POC resources. Their metadata could also be updated through the API,
  but for now these objects are available only as data sources (`arin_org`,
  `arin_poc`).
- Org and NET creation, deletion, reassignment, and reallocation. These are
  ticketed requests to ARIN rather than synchronous API operations.
- POC-to-org link management.
- An ASN registry resource. Reg-RWS has no ASN endpoint. The AS name and
  description are in IRR `aut-num`, and the geofeed reference is in the NET
  public comments.
- Delegation creation and deletion. Delegations exist implicitly for each net.
  `arin_delegation` updates existing delegations, and DNS changes can take up to
  24 hours to propagate.

Binary cache:

- Cache: <https://cache.ysun.co>
- Key: `cache.ysun.co-1:WxPYwT5g3kt9XhUhHPpNLZKI9HIOsVVAuqSHpok8Qt4=`
