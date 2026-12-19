# Changelog

## [1.9.0](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.8.0...v1.9.0) (2026-12-19)


### Features

* **ci:** enforce docs, examples, and schema checks in Go tests, lefthook, and CI ([662d668](https://github.com/rixlhq/terraform-provider-rixl/commit/662d6685b00a975d2fde92650230f775d15ff542))
* **docs:** add API coverage matrix guide ([1169383](https://github.com/rixlhq/terraform-provider-rixl/commit/11693837ae9935f3ee2bf3e4853fdd35ceaa9642))
* **docs:** add billing and subscriptions data source examples ([61cbe03](https://github.com/rixlhq/terraform-provider-rixl/commit/61cbe0375c8a5a41564d429feb1da9fcbce6ee0b))
* **docs:** add dashboards and analytics data source examples ([9dce87d](https://github.com/rixlhq/terraform-provider-rixl/commit/9dce87d21a2f87b1d4159307a24456f32fb98afe))
* **docs:** add IAM data source examples ([bf9f99d](https://github.com/rixlhq/terraform-provider-rixl/commit/bf9f99d99617becc71a7a40f831784c0331cbb13))
* **docs:** add import examples for billing and subscription resources ([8b79f72](https://github.com/rixlhq/terraform-provider-rixl/commit/8b79f72460426a5f5dba0edc6a2ff1b4d8fc0c92))
* **docs:** add import examples for organization, access, and webhook resources ([8527812](https://github.com/rixlhq/terraform-provider-rixl/commit/8527812726da7adbfd77d4856727fd1b28fa4daf))
* **docs:** add import examples for project, domain, and dashboard resources ([8d2c448](https://github.com/rixlhq/terraform-provider-rixl/commit/8d2c44816e85303542345a88b0622f7ac1837e1c))
* **docs:** add importing and state management guide ([913df8b](https://github.com/rixlhq/terraform-provider-rixl/commit/913df8b73141209e542bbfc46c372aa636287064))
* **docs:** add OpenTofu note, links, and guide refs to index template ([4576231](https://github.com/rixlhq/terraform-provider-rixl/commit/45762311d38fce7f7fff060173d8bc9b08a85033))
* **docs:** add OpenTofu support, data source links, and guide refs to README ([982d31b](https://github.com/rixlhq/terraform-provider-rixl/commit/982d31b318c4e248625ce098af8c7aea298d2c54))
* **docs:** add organizations and collaboration data source examples ([3fec1b8](https://github.com/rixlhq/terraform-provider-rixl/commit/3fec1b80300d4e814a75ec3b5387925dd62cc51e))
* **docs:** add projects and content data source examples ([cd3f69f](https://github.com/rixlhq/terraform-provider-rixl/commit/cd3f69f9d1efd4210f23048fe8d337743f4c5873))
* **docs:** add video and media data source examples ([0bf503f](https://github.com/rixlhq/terraform-provider-rixl/commit/0bf503f5b8f2b0819d5cd45206e85a05035b6bdc))
* **docs:** document unsupported import on non-importable resource templates ([97b606f](https://github.com/rixlhq/terraform-provider-rixl/commit/97b606f74615249c6fcc75b33b2aa07545eae83f))
* **docs:** regenerate Terraform Registry documentation ([e39cd09](https://github.com/rixlhq/terraform-provider-rixl/commit/e39cd094e4e818f62dbd39a924e234164d7b2963))
* **provider:** add attribute descriptions for auth, credentials, projects, and webhooks ([a13fcb3](https://github.com/rixlhq/terraform-provider-rixl/commit/a13fcb3ef65e164f9987414824ef674fcae273bd))
* **provider:** add attribute descriptions for content, dashboards, and schema check ([0052c66](https://github.com/rixlhq/terraform-provider-rixl/commit/0052c6696c58b76afb74fff59cb3e06053a2a6a9))
* **provider:** add attribute descriptions for domains and billing resources ([5ad2b1c](https://github.com/rixlhq/terraform-provider-rixl/commit/5ad2b1c4fcd0ec53474b1753a3811c59bc26d69e))
* **provider:** add attribute descriptions for media resources ([6bab6de](https://github.com/rixlhq/terraform-provider-rixl/commit/6bab6de0b6cfd16fa76d16f4d12a9bd4e149fc5c))
* **provider:** add attribute descriptions for organization and IAM resources ([bc78e0e](https://github.com/rixlhq/terraform-provider-rixl/commit/bc78e0e02e90dfd2e4da067f051da6fafa834597))
* **provider:** add attribute descriptions to shared media schemas ([50e0f67](https://github.com/rixlhq/terraform-provider-rixl/commit/50e0f67928575d753f91b26aca0cf41fa0978cb1))
* **provider:** update SDK to v0.10.0 and sync with current OpenAPI ([#48](https://github.com/rixlhq/terraform-provider-rixl/issues/48)) ([13d768c](https://github.com/rixlhq/terraform-provider-rixl/commit/13d768c0bc3cf246ca2b69e1481b1b6a59301d9e))


### Bug Fixes

* **docs:** fix README import examples, base URL, and category mapping ([ecbef71](https://github.com/rixlhq/terraform-provider-rixl/commit/ecbef7121b4d2991f0a8a6a2d75e1f8e8affebd2))
* **docs:** standardize version constraint and add links in existing guides ([cd83fde](https://github.com/rixlhq/terraform-provider-rixl/commit/cd83fde1a4756a95d61bc615c97e637404f57a7c))
* **docs:** update provider example version constraint and env var comments ([22e6611](https://github.com/rixlhq/terraform-provider-rixl/commit/22e66118d40614d38166a548792f97f2c15baa97))
* **docs:** use dynamic .Description in remaining data-source templates ([a1a0a66](https://github.com/rixlhq/terraform-provider-rixl/commit/a1a0a661be381e883b65619738e779abf4ef1512))
* **docs:** use extensionless registry links in non-importable resource templates ([23f0a07](https://github.com/rixlhq/terraform-provider-rixl/commit/23f0a078535b704522ad3ceca1470f5e73e0452d))
* **docs:** use schema description and import block in webhook_endpoint template ([a245ed0](https://github.com/rixlhq/terraform-provider-rixl/commit/a245ed0d6c099e78fdc91bdefceb434743583d34))

## [1.8.0](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.7.0...v1.8.0) (2026-12-19)


### Features

* **docs:** add data source usage examples and clean template fallbacks ([#42](https://github.com/rixlhq/terraform-provider-rixl/issues/42)) ([8608e09](https://github.com/rixlhq/terraform-provider-rixl/commit/8608e096c8568e9fa993fe23f562f5275c3fdfd5))
* **docs:** add registry guides, resource subcategories, and search engine optimization ([#35](https://github.com/rixlhq/terraform-provider-rixl/issues/35)) ([f31123c](https://github.com/rixlhq/terraform-provider-rixl/commit/f31123c5cad9ee3216c94c9c5b121e6da016ddff))
* **docs:** expand guides, optimize README and enhance SEO keywords ([#39](https://github.com/rixlhq/terraform-provider-rixl/issues/39)) ([dec499f](https://github.com/rixlhq/terraform-provider-rixl/commit/dec499fdf32667693be3459e27fbf9fcc0908102))
* **provider:** bump sdk to v0.9.0 and implement import support with drift detection ([#43](https://github.com/rixlhq/terraform-provider-rixl/issues/43)) ([4c6af41](https://github.com/rixlhq/terraform-provider-rixl/commit/4c6af4165ff41bbfb237e0db1c4be3a806987834))
* **provider:** embed data source descriptions and expand test coverage ([#38](https://github.com/rixlhq/terraform-provider-rixl/issues/38)) ([25aae05](https://github.com/rixlhq/terraform-provider-rixl/commit/25aae05bed8d6b31c7d8298d84b7b250991c2f26))


### Bug Fixes

* add MIT license and update repository licensing ([df02d38](https://github.com/rixlhq/terraform-provider-rixl/commit/df02d388fdf8a45af99f7f8f19b6dd7ee4c934d9))
* **ci:** coordinate goreleaser draft and release-please tag configuration ([4a045e9](https://github.com/rixlhq/terraform-provider-rixl/commit/4a045e9ec95f31177feaf3ca4da4eaf139e9d388))
* **docs:** align custom domain documentation with API and purge CDN references ([#41](https://github.com/rixlhq/terraform-provider-rixl/issues/41)) ([0fa7bd9](https://github.com/rixlhq/terraform-provider-rixl/commit/0fa7bd9ff417fba07baeb406ffa3e4865198f035))
* **docs:** synchronize guide code examples, resource schemas, and cross-references ([#40](https://github.com/rixlhq/terraform-provider-rixl/issues/40)) ([f30b289](https://github.com/rixlhq/terraform-provider-rixl/commit/f30b28929d98a50bf81176f19ddb3238df3c702e))

## [1.7.0](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.6.0...v1.7.0) (2026-10-19)


### Features

* **docs:** enhance registry documentation, add resource examples, and optimize SEO ([#33](https://github.com/rixlhq/terraform-provider-rixl/issues/33)) ([00bd7cf](https://github.com/rixlhq/terraform-provider-rixl/commit/00bd7cf9c60ee029a29c794006bc4bc4be70ae44))

## [1.6.0](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.5.0...v1.6.0) (2026-10-19)


### Features

* **provider:** replace legacy generated resource schemas with typed definitions and implement updates ([#31](https://github.com/rixlhq/terraform-provider-rixl/issues/31)) ([cd714f1](https://github.com/rixlhq/terraform-provider-rixl/commit/cd714f1121c988dae7f0f0348cb1d3f7ec3bbbf8))

## [1.5.0](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.4.0...v1.5.0) (2026-10-19)


### Features

* **provider:** implement strongly typed terraform plugin framework resources ([#29](https://github.com/rixlhq/terraform-provider-rixl/issues/29)) ([58f6276](https://github.com/rixlhq/terraform-provider-rixl/commit/58f62760989590b2b1c9accb26d9618517ab5820))

## [1.4.0](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.3.1...v1.4.0) (2026-10-19)


### Features

* **provider:** eliminate custom generator scripts and adopt idiomatic Go provider toolchain ([#27](https://github.com/rixlhq/terraform-provider-rixl/issues/27)) ([fb6e8ac](https://github.com/rixlhq/terraform-provider-rixl/commit/fb6e8ac2ac91a8de70fb73ab6da28565e77518aa))

## [1.3.1](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.3.0...v1.3.1) (2026-10-19)


### Bug Fixes

* **generator:** clean timestamp docs and integrate codegen tools into mise ([#24](https://github.com/rixlhq/terraform-provider-rixl/issues/24)) ([a3e7a08](https://github.com/rixlhq/terraform-provider-rixl/commit/a3e7a08cabe5163b8284a559f795e8bdc02b8ce6))

## [1.3.0](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.2.0...v1.3.0) (2026-10-19)


### Features

* **provider:** sync schemas with latest openapi spec and fix generator pipeline ([#22](https://github.com/rixlhq/terraform-provider-rixl/issues/22)) ([e297504](https://github.com/rixlhq/terraform-provider-rixl/commit/e297504093a8dd66e5b06e4b22289294d2f942a5))

## [1.2.0](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.1.0...v1.2.0) (2026-10-19)


### Features

* **provider:** wire version into framework metadata and user-agent ([#20](https://github.com/rixlhq/terraform-provider-rixl/issues/20)) ([3d6d006](https://github.com/rixlhq/terraform-provider-rixl/commit/3d6d006ab956ae368352b15da8d6d2c0387f1c78))

## [1.1.0](https://github.com/rixlhq/terraform-provider-rixl/compare/v1.0.0...v1.1.0) (2026-10-19)


### Features

* **provider:** add rixl_auth_provider_connection resource ([89f6432](https://github.com/rixlhq/terraform-provider-rixl/commit/89f64320456df21cffad454d8dbc1d3373c94235))
* **provider:** add rixl_video_chapters collection resource ([84eaf47](https://github.com/rixlhq/terraform-provider-rixl/commit/84eaf47a36b92bf808d453f8ac8a39d0b1973cd5))


### Bug Fixes

* **provider:** add provider schema description for registry docs ([39f0d34](https://github.com/rixlhq/terraform-provider-rixl/commit/39f0d34e9cbd2a2c46b0b7a828770ce67a31903a))
* **provider:** add state upgrade for payment_method provider rename ([f617513](https://github.com/rixlhq/terraform-provider-rixl/commit/f6175137f1952a6e307274eff69e99a1b90316ae))
* **provider:** regenerate schemas with concise RFC 3339 timestamp docs ([ebaca70](https://github.com/rixlhq/terraform-provider-rixl/commit/ebaca700dfc1071f20baac546c99a436ed7a16e8))
* **provider:** rename payment_method provider attr to provider_name ([ddda6e3](https://github.com/rixlhq/terraform-provider-rixl/commit/ddda6e365f4bd8c024626ec4e69520147cdecd8b))
* **provider:** validate chapter uniqueness and ordering, preserve fractional positions on delete, and compensate create failures ([5461f97](https://github.com/rixlhq/terraform-provider-rixl/commit/5461f975c0a3592b226ab7fbf276a33139744076))
* **tools:** include organization and blog_subscription in MANUAL_RESOURCES ([5bf2a46](https://github.com/rixlhq/terraform-provider-rixl/commit/5bf2a46935bf1bacbf56c1f44420e73deee7e03d))
* **tools:** sanitize protobuf Timestamp descriptions in generated spec ([fc2e00c](https://github.com/rixlhq/terraform-provider-rixl/commit/fc2e00caad54a2e46c9235019a326de7badf4092))

## 1.0.0 (2026-10-10)


### Features

* bootstrap Rixl Terraform provider repository ([9cdde05](https://github.com/rixlhq/terraform-provider-rixl/commit/9cdde059f32ecd72dce210c4987072299c81f549))
* **datasource:** map pagination, sort, and filter config to query parameters ([116b2fd](https://github.com/rixlhq/terraform-provider-rixl/commit/116b2fd56e59a22f6165e13d059c6f43a0f2016b))
* expand data source coverage from latest OpenAPI spec ([e7df606](https://github.com/rixlhq/terraform-provider-rixl/commit/e7df606adb537eff05aa6d1410e42cde9da4d428))
* expand data source coverage from latest OpenAPI spec ([fab1292](https://github.com/rixlhq/terraform-provider-rixl/commit/fab129205f0e665fde639a7cfb0fb961bc3c525b))
* implement provider scaffolding, API client, value conversion, feed resource, and data sources ([e100c09](https://github.com/rixlhq/terraform-provider-rixl/commit/e100c0988b2fafdce9b9b7064b434c13b38489ea))
