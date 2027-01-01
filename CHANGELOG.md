# Changelog

## [1.5.0](https://github.com/floci-io/testcontainers-floci-go/compare/v1.4.0...v1.5.0) (2027-01-01)


### Features

* **aws:** add the Floci AWS 2.6.0 settings and EMR Containers ([#78](https://github.com/floci-io/testcontainers-floci-go/issues/78)) ([ea3cb32](https://github.com/floci-io/testcontainers-floci-go/commit/ea3cb324538b7c32fd05fe585e43775773a84596))

## [1.4.0](https://github.com/floci-io/testcontainers-floci-go/compare/v1.3.0...v1.4.0) (2026-12-23)


### Features

* expand typed service configuration across clouds ([#68](https://github.com/floci-io/testcontainers-floci-go/issues/68)) ([ff09b6e](https://github.com/floci-io/testcontainers-floci-go/commit/ff09b6ed92a21cfdd0b320d2eb975aeb1a9a6ab7))


### Bug Fixes

* **config:** preserve canonical settings and legacy overrides ([d4a5e8d](https://github.com/floci-io/testcontainers-floci-go/commit/d4a5e8d7a5e4802d306c414b870de3caba322a09))
* **config:** reconcile aliases after Docker config modifiers ([c8ed4d9](https://github.com/floci-io/testcontainers-floci-go/commit/c8ed4d95ec41b65e1a0db09f5400c325da73b830))

## [1.3.0](https://github.com/floci-io/testcontainers-floci-go/compare/v1.2.0...v1.3.0) (2026-12-18)


### Features

* call the /_floci control plane on every cloud, with a fallback for older images ([#53](https://github.com/floci-io/testcontainers-floci-go/issues/53)) ([f2ff15a](https://github.com/floci-io/testcontainers-floci-go/commit/f2ff15a8cddb847793d57e855899fd05264ec7b8))


### Bug Fixes

* **aws:** harden EMR docker runner gating and base URL wrapper ordering ([ab065b1](https://github.com/floci-io/testcontainers-floci-go/commit/ab065b1a738e81daefb3b7ec425aa9488fb7b5ff))
* **aws:** mount Docker socket for EMR docker runner and set FLOCI_BASE_URL ([5da35a3](https://github.com/floci-io/testcontainers-floci-go/commit/5da35a3eaf0950c4b395f04466df52522218f8ae))
* **aws:** mount Docker socket for EMR docker runner and set FLOCI_BASE_URL ([#58](https://github.com/floci-io/testcontainers-floci-go/issues/58)) ([702140e](https://github.com/floci-io/testcontainers-floci-go/commit/702140e62e4488d1c48929574320e4256ffdf0b9))
* **aws:** preserve endpoint overrides and refresh startup state ([e5e9a9e](https://github.com/floci-io/testcontainers-floci-go/commit/e5e9a9e2490b54696428c9d66409dc85c71f4d4d))
* **core:** honor cleared entrypoints when wrapping startup ([3287d0b](https://github.com/floci-io/testcontainers-floci-go/commit/3287d0b65c4a5b3dc6ebd5bd9ae63d6e511a6e5d))
* **core:** resolve base URL image command in ConfigModifier ([2804379](https://github.com/floci-io/testcontainers-floci-go/commit/2804379da93a2ef8c614cbf161451ec7ef0c4b6b))
* **core:** wait for initialization hooks during startup ([#65](https://github.com/floci-io/testcontainers-floci-go/issues/65)) ([bf32111](https://github.com/floci-io/testcontainers-floci-go/commit/bf321115fdae7c0a0c1635b48e73940e58b67068))

## [1.2.0](https://github.com/floci-io/testcontainers-floci-go/compare/v1.1.0...v1.2.0) (2026-10-15)


### Features

* **az:** add the flociaz package for the Floci Azure emulator ([#31](https://github.com/floci-io/testcontainers-floci-go/issues/31)) ([0b1022b](https://github.com/floci-io/testcontainers-floci-go/commit/0b1022b0629b28bd72a7cfab67f4da5ec7007fb9))
* **gcp:** add the flocigcp package for the Floci GCP emulator ([#33](https://github.com/floci-io/testcontainers-floci-go/issues/33)) ([a79f9ac](https://github.com/floci-io/testcontainers-floci-go/commit/a79f9ac4278c0bd4651dfc3569c8ed733e9d2ec1))
* **oci:** add the flocioci package for the Floci OCI emulator ([#35](https://github.com/floci-io/testcontainers-floci-go/issues/35)) ([c376827](https://github.com/floci-io/testcontainers-floci-go/commit/c37682758f347f40cf06c753fd80786518ee3f2d))

## [1.1.0](https://github.com/floci-io/testcontainers-floci-go/compare/v1.0.0...v1.1.0) (2026-10-10)


### Features

* shared core with a cloud descriptor; AWS module moves to flociaws ([#17](https://github.com/floci-io/testcontainers-floci-go/issues/17)) ([fbfa4ee](https://github.com/floci-io/testcontainers-floci-go/commit/fbfa4eecab0787b195e2c3cef7779e0d45020d8e))


### Bug Fixes

* remove Floci's sibling containers on Terminate; advertise a reachable RDS endpoint ([#19](https://github.com/floci-io/testcontainers-floci-go/issues/19)) ([28ac22d](https://github.com/floci-io/testcontainers-floci-go/commit/28ac22de8a4c873738f56edd5a88c2d03ebba2a7))

## 1.0.0 (2026-10-07)


* feat!: Run follows the testcontainers-go module convention ([#12](https://github.com/floci-io/testcontainers-floci-go/issues/12)) ([a89718a](https://github.com/floci-io/testcontainers-floci-go/commit/a89718a84db3ce25e55442296c3b31334a23c584)), closes [#3](https://github.com/floci-io/testcontainers-floci-go/issues/3)


### Bug Fixes

* compilation issue ([97d479b](https://github.com/floci-io/testcontainers-floci-go/commit/97d479bbebdd32d2e967edb4d6d723c0287c8853))
* stop publishing ~420 service ports to the host by default ([#7](https://github.com/floci-io/testcontainers-floci-go/issues/7)) ([a1bf81d](https://github.com/floci-io/testcontainers-floci-go/commit/a1bf81db788b681526843f66eca7e16b32e4eb69))
* update to make testcontainers go standard ([#4](https://github.com/floci-io/testcontainers-floci-go/issues/4)) ([c2e1c03](https://github.com/floci-io/testcontainers-floci-go/commit/c2e1c031b558180a76e4e12a1c85503eaeb947ad))


### Features

* add DynamoDB/SQS/SNS/Lambda examples, CI matrix, and fix module tagging ([7c52b8f](https://github.com/floci-io/testcontainers-floci-go/commit/7c52b8f5dce636635239cb901eca9bc1221d3367))


### BREAKING CHANGES

* Run takes the image as its second argument and accepts
testcontainers.ContainerCustomizer options: floci.Run(ctx) becomes
floci.Run(ctx, "floci/floci:latest"), and closures become
floci.Option(...) or the package-level options. Stop(ctx) is removed
because it shadowed testcontainers.Container's Stop; use Terminate or
testcontainers.CleanupContainer.

Signed-off-by: Hector Ventura <hectorvent@gmail.com>
