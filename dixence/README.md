# Dixence's version of the Helm provider

Upstream's [Helm provider](https://github.com/hashicorp/terraform-provider-helm), unchanged but for its fixes. They are for `experiments = { manifest = true }`, which shows in a plan what a release would change in the cluster. Maintained automatically by [Dixence](https://dixence.dev).

Each fix is one commit on top of upstream's release, on the [`main`](https://github.com/dixence/terraform-provider-helm/commits/main) branch, and alone on a `patch/` branch. Each new stable upstream release gets its tag here once the fixes apply on it, until upstream carries them.

`tofu init` and `terraform init` install it from `downloads.dixence.cloud`, signed, with no setting on your machine.

## Switch to it

Take the [tag](https://github.com/dixence/terraform-provider-helm/tags) that builds on the upstream release you run: `v1.2.3-dixence.1` is upstream's `1.2.3`, then our first version of it. Name it in your module:

```hcl
terraform {
  required_providers {
    helm = {
      source  = "downloads.dixence.cloud/forks/helm"
      version = "<upstream's version>-dixence.<number>"
    }
  }
}
```

Then move an existing state once, and initialize again. With Terraform, the same commands start with `terraform`:

```sh
tofu state replace-provider hashicorp/helm downloads.dixence.cloud/forks/helm
tofu init
```

Write the version exactly. A version with a suffix is left out of a range such as `~> 3.0`.

It is built for Linux, macOS and Windows, on amd64 and arm64.

## Go back to upstream

Put `source = "hashicorp/helm"` and upstream's version back, then run the same two commands with the two addresses swapped.

## Build it yourself

For another platform, or to read what you run. With [Go](https://go.dev/dl/) and git:

```sh
version=<upstream's version>-dixence.<number>
git clone --depth 1 --branch "v$version" https://github.com/dixence/terraform-provider-helm
cd terraform-provider-helm
folder=~/.terraform.d/plugins/downloads.dixence.cloud/forks/helm/$version/$(go env GOOS)_$(go env GOARCH)
mkdir -p "$folder"
export GOTOOLCHAIN=go$(awk '/^go /{print $2}' go.mod) CGO_ENABLED=0
go build -trimpath -ldflags "-X main.Version=$version" -o "$folder/terraform-provider-helm_v$version" .
```

Upstream's code needs the Go of its `go.mod`, which `GOTOOLCHAIN` makes Go fetch. OpenTofu and Terraform look in that folder first.

## Report a problem

If upstream's own version has the problem too, [report it there](https://github.com/hashicorp/terraform-provider-helm/issues).

The licence is upstream's, [MPL-2.0](/LICENSE). This project is not affiliated with upstream's authors.
