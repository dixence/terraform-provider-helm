<a href="https://terraform.io">
    <img src=".github/tf.png" alt="Terraform logo" title="Terraform" align="left" height="50" />
</a>

# Helm Provider for Terraform [![Actions Status](https://github.com/hashicorp/terraform-provider-helm/workflows/tests/badge.svg)](https://github.com/hashicorp/terraform-provider-helm/actions)[![GitHub tag (latest SemVer)](https://img.shields.io/github/v/tag/hashicorp/terraform-provider-helm?label=release)](https://github.com/hashicorp/terraform-provider-helm/releases)[![license](https://img.shields.io/github/license/hashicorp/terraform-provider-helm.svg)]()[![Go Report Card](https://goreportcard.com/badge/github.com/hashicorp/terraform-provider-helm)](https://goreportcard.com/report/github.com/hashicorp/terraform-provider-helm)

> [!IMPORTANT]
> **This is Dixence's version of the [Helm provider](https://github.com/hashicorp/terraform-provider-helm), a fork maintained automatically by [Dixence](https://dixence.dev).** Each release is upstream's with the fixes below on top, one commit each, until upstream carries them. [See everything that differs from upstream](https://github.com/hashicorp/terraform-provider-helm/compare/main...dixence:terraform-provider-helm:main).

## What this version fixes

With `experiments = { manifest = true }`, a plan shows what a Helm release would change in the cluster, instead of only its version and values: you read the change before you apply it. These bugs make an apply fail once it is on.

- **A release that uses a value known only at apply.** A password, an address or an id that another resource creates in the same run, passed through `values` or `set_list`, was planned as an empty string. The apply then stopped with `Provider produced inconsistent final plan`, so a new environment could not be created in one run. The plan now says that the manifest will be known at apply. [Diff](https://github.com/hashicorp/terraform-provider-helm/compare/main...dixence:terraform-provider-helm:patch/0001-Defer-the-manifest-when-values-are-unknown-at-plan), upstream [#829](https://github.com/hashicorp/terraform-provider-helm/issues/829), [#805](https://github.com/hashicorp/terraform-provider-helm/issues/805), [#1851](https://github.com/hashicorp/terraform-provider-helm/pull/1851).
- **A release that creates its own namespace.** The cluster cannot preview resources in a namespace that does not exist yet, so the plan left them out. The first apply then ended with `Provider produced inconsistent result after apply`, after the chart was installed. The plan now says that these resources will be known at apply. [Diff](https://github.com/hashicorp/terraform-provider-helm/compare/main...dixence:terraform-provider-helm:patch/0002-Keep-planned-resources-unknown-in-a-new-namespace).

The rest is this page, and upstream's GitHub workflows removed.

## Switch to this version

Take the [tag](https://github.com/dixence/terraform-provider-helm/tags) that builds on the upstream release you run: `v1.2.3-dixence.1` is upstream's `1.2.3`, then our first version of it. `tofu init` and `terraform init` install it from `downloads.dixence.cloud`, signed, with no setting on your machine:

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

Write the version exactly: a version with a suffix is left out of a range such as `~> 3.0`. It is built for Linux, macOS and Windows, on amd64 and arm64.

Then move an existing state once, and initialize again. With Terraform, the same commands start with `terraform`:

```sh
tofu state replace-provider hashicorp/helm downloads.dixence.cloud/forks/helm
tofu init
```

To go back, put `source = "hashicorp/helm"` and upstream's version back, then run the same two commands with the two addresses swapped.

<details>
<summary>Build it yourself</summary>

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

</details>

If upstream's own version has your problem too, [report it there](https://github.com/hashicorp/terraform-provider-helm/issues). The licence is upstream's, [MPL-2.0](/LICENSE). This project is not affiliated with upstream's authors.

## Upstream's README

- [Documentation](https://www.terraform.io/docs/providers/helm/index.html)
- [#terraform-providers in Kubernetes Slack](https://kubernetes.slack.com/messages/CJY6ATQH4) ([Sign up here](http://slack.k8s.io/))

This is the [Helm](https://github.com/kubernetes/helm) provider for [Terraform](https://www.terraform.io/).

This provider allows you to install and manage [Helm Charts](https://artifacthub.io/packages/search?kind=0&sort=relevance&page=1) in your Kubernetes cluster using Terraform.


## Contents

* [Requirements](#requirements)
* [Getting Started](#getting-started)
* [Contributing to the provider](#contributing)

## Requirements

-	[Terraform](https://www.terraform.io/downloads.html) v1.x.x
-	[Go](https://golang.org/doc/install) v1.22.x (to build the provider plugin)

## Getting Started

This is a small example of how to install the nginx ingress controller chart. Please read the [documentation](https://www.terraform.io/docs/providers/helm/index.html) for more
information.

```hcl
provider "helm" {
  kubernetes = {
    config_path = "~/.kube/config"
  }
}

resource "helm_release" "nginx_ingress" {
  name       = "nginx-ingress-controller"

  repository = "oci://registry-1.docker.io/bitnamicharts"
  chart      = "nginx-ingress-controller"

  set = [
    {
    name  = "service.type"
    value = "ClusterIP"
    }
  ]
}
```

## Contributing

The Helm Provider for Terraform is the work of many contributors. We appreciate your help!

To contribute, please read the [contribution guidelines](_about/CONTRIBUTING.md). You may also [report an issue](https://github.com/hashicorp/terraform-provider-helm/issues/new/choose). Once you've filed an issue, it will follow the [issue lifecycle](_about/ISSUES.md).

Also available are some answers to [Frequently Asked Questions](_about/FAQ.md).
