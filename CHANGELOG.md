# Changelog

## [0.5.0](https://github.com/smoketurner/terraform-provider-apple/compare/v0.4.2...v0.5.0) (2026-12-27)


### Features

* support App Store Connect API 4.6.1 ([#156](https://github.com/smoketurner/terraform-provider-apple/issues/156)) ([bbf594f](https://github.com/smoketurner/terraform-provider-apple/commit/bbf594ff9fa901ebc943339b767cae46027ae7c7))

## [0.4.2](https://github.com/smoketurner/terraform-provider-apple/compare/v0.4.1...v0.4.2) (2026-12-27)


### Bug Fixes

* read bundle ID capabilities without a limit ([#153](https://github.com/smoketurner/terraform-provider-apple/issues/153)) ([1117ec7](https://github.com/smoketurner/terraform-provider-apple/commit/1117ec7aa94dd82a23d07aaba1bd97e9bd0db9ed))

## [0.4.1](https://github.com/smoketurner/terraform-provider-apple/compare/v0.4.0...v0.4.1) (2026-12-27)


### Bug Fixes

* keep the configured platform of a UNIVERSAL bundle ID ([#152](https://github.com/smoketurner/terraform-provider-apple/issues/152)) ([11f2033](https://github.com/smoketurner/terraform-provider-apple/commit/11f2033aa36d46b64899aa8b9cb84582cdffd0e6))
* use App Store Connect's maximum limit (200) for relationship linkages ([#131](https://github.com/smoketurner/terraform-provider-apple/issues/131)) ([5efa04a](https://github.com/smoketurner/terraform-provider-apple/commit/5efa04a29e4d24ec766d5b822706931aab03be39))

## [0.4.0](https://github.com/smoketurner/terraform-provider-apple/compare/v0.3.0...v0.4.0) (2026-11-17)


### Features

* add advanced App Clip experiences and tester invocations ([#117](https://github.com/smoketurner/terraform-provider-apple/issues/117)) ([3fd96ba](https://github.com/smoketurner/terraform-provider-apple/commit/3fd96ba1d1f7d4166a1e09b88d3b31958c678303))
* add alternative distribution resources ([#118](https://github.com/smoketurner/terraform-provider-apple/issues/118)) ([49b990b](https://github.com/smoketurner/terraform-provider-apple/commit/49b990b08327a7bea4e2ac3f2d9ea33b54b4bef9))
* add analytics report requests and report lookups ([#121](https://github.com/smoketurner/terraform-provider-apple/issues/121)) ([3042f76](https://github.com/smoketurner/terraform-provider-apple/commit/3042f7654442becdd7c84a33aa7cf20124d33fa6))
* add custom product pages ([#112](https://github.com/smoketurner/terraform-provider-apple/issues/112)) ([6e9a6db](https://github.com/smoketurner/terraform-provider-apple/commit/6e9a6db7e8fdbeb7c65a73d9c9a8434b3a8adbeb))
* add default App Clip experiences ([#116](https://github.com/smoketurner/terraform-provider-apple/issues/116)) ([fb118c3](https://github.com/smoketurner/terraform-provider-apple/commit/fb118c384fbb17ea474cea0155b8984b791615af))
* add Game Center achievements ([#123](https://github.com/smoketurner/terraform-provider-apple/issues/123)) ([13c7e3f](https://github.com/smoketurner/terraform-provider-apple/commit/13c7e3fa3eabfb0ea81636bf23bb1147312d2cfa))
* add Game Center activities and challenges ([#126](https://github.com/smoketurner/terraform-provider-apple/issues/126)) ([ef40b23](https://github.com/smoketurner/terraform-provider-apple/commit/ef40b23145561d94261d0b4cc580783156feef79))
* add Game Center details, groups and app versions ([#122](https://github.com/smoketurner/terraform-provider-apple/issues/122)) ([6f818b1](https://github.com/smoketurner/terraform-provider-apple/commit/6f818b15b689527b5df05c6cdd1a1ae3970957f2))
* add Game Center leaderboard sets ([#125](https://github.com/smoketurner/terraform-provider-apple/issues/125)) ([105d158](https://github.com/smoketurner/terraform-provider-apple/commit/105d158de53275ca7ccf3183092f28d4fd41af6e))
* add Game Center leaderboards ([#124](https://github.com/smoketurner/terraform-provider-apple/issues/124)) ([f27555d](https://github.com/smoketurner/terraform-provider-apple/commit/f27555def4493e59ee8629146cacaf8edd5a1034))
* add Game Center matchmaking ([#127](https://github.com/smoketurner/terraform-provider-apple/issues/127)) ([d08cf80](https://github.com/smoketurner/terraform-provider-apple/commit/d08cf807e031c440dfb075a5d0f7bf49fc56a778))
* add Game Center ordering and challenge versions ([#129](https://github.com/smoketurner/terraform-provider-apple/issues/129)) ([ac401c7](https://github.com/smoketurner/terraform-provider-apple/commit/ac401c70d0505e7a2b5893e8e77acc5e32986b84))
* add in-app events ([#111](https://github.com/smoketurner/terraform-provider-apple/issues/111)) ([510c918](https://github.com/smoketurner/terraform-provider-apple/commit/510c918237161114bdd4df78bda129b4cb57704d))
* add product page optimization experiments ([#115](https://github.com/smoketurner/terraform-provider-apple/issues/115)) ([9887436](https://github.com/smoketurner/terraform-provider-apple/commit/9887436254fb0105ce4a61ff47bc28c4f277c5b4))
* add retention messaging from API spec 4.6 ([#109](https://github.com/smoketurner/terraform-provider-apple/issues/109)) ([f46c2d9](https://github.com/smoketurner/terraform-provider-apple/commit/f46c2d9a91d048888d141406e305858fa53edb82))
* add Xcode Cloud workflows, lookups and build runs ([#119](https://github.com/smoketurner/terraform-provider-apple/issues/119)) ([a8f4180](https://github.com/smoketurner/terraform-provider-apple/commit/a8f4180de9a1aa2eecd3c540456b6d7eda8ff39f))

## [0.3.0](https://github.com/smoketurner/terraform-provider-apple/compare/v0.2.0...v0.3.0) (2026-11-03)


### Features

* add app pricing and availability ([#32](https://github.com/smoketurner/terraform-provider-apple/issues/32)) ([a2db774](https://github.com/smoketurner/terraform-provider-apple/commit/a2db7749db7f5f0749f3875e281f9b0a71bbf9f2))
* add App Store versions, review and release ([#31](https://github.com/smoketurner/terraform-provider-apple/issues/31)) ([e29bbf1](https://github.com/smoketurner/terraform-provider-apple/commit/e29bbf11c07dab12fa8b76ac57bcf23ba5ff2cad))
* add app-level App Store metadata ([#29](https://github.com/smoketurner/terraform-provider-apple/issues/29)) ([47e2fe2](https://github.com/smoketurner/terraform-provider-apple/commit/47e2fe2148eff77710a2100ac133df7c383f5dbb))
* add Apple-hosted background assets ([#44](https://github.com/smoketurner/terraform-provider-apple/issues/44)) ([dac398e](https://github.com/smoketurner/terraform-provider-apple/commit/dac398e31ef0857e7d0e2d030fbfc6dd554d79f6))
* add in-app purchase pricing, availability and sandbox testers ([#38](https://github.com/smoketurner/terraform-provider-apple/issues/38)) ([a2c4cf7](https://github.com/smoketurner/terraform-provider-apple/commit/a2c4cf7e6db48d07595878747111743c7b1b1956))
* add in-app purchases with localizations, images and review ([#37](https://github.com/smoketurner/terraform-provider-apple/issues/37)) ([3efc332](https://github.com/smoketurner/terraform-provider-apple/commit/3efc332ac558c08d922d890406a2e755ffc7f4b8))
* add nominations and search keywords; resolve issue 5 ([#33](https://github.com/smoketurner/terraform-provider-apple/issues/33)) ([ddfdb57](https://github.com/smoketurner/terraform-provider-apple/commit/ddfdb575cc90c4eec4295b89d857a3291bca2261))
* add offer codes; resolve issue 7 ([#43](https://github.com/smoketurner/terraform-provider-apple/issues/43)) ([4586453](https://github.com/smoketurner/terraform-provider-apple/commit/4586453dd9708516fc501f95b0030296c88b5046))
* add review attachments, declaration documents and routing coverage ([#36](https://github.com/smoketurner/terraform-provider-apple/issues/36)) ([a1e28af](https://github.com/smoketurner/terraform-provider-apple/commit/a1e28afcd6331145c32d4f3f05d9ae68c3a78bb7))
* add screenshot and app preview sets ([#35](https://github.com/smoketurner/terraform-provider-apple/issues/35)) ([2155eba](https://github.com/smoketurner/terraform-provider-apple/commit/2155ebad878aa2344ab0400701bc5543d70e8f8d))
* add subscription groups and subscriptions ([#40](https://github.com/smoketurner/terraform-provider-apple/issues/40)) ([d73c3bc](https://github.com/smoketurner/terraform-provider-apple/commit/d73c3bc86759d3336d0693d48dae39ab4cefd89a))
* add subscription offers and promoted purchases ([#42](https://github.com/smoketurner/terraform-provider-apple/issues/42)) ([bd814bf](https://github.com/smoketurner/terraform-provider-apple/commit/bd814bfc48b7754d8cac7b910f0bdd2eb3e43c13))
* add subscription prices, plan availability and grace period ([#41](https://github.com/smoketurner/terraform-provider-apple/issues/41)) ([2651ca5](https://github.com/smoketurner/terraform-provider-apple/commit/2651ca5b134419b10c53cd4430b18dbb0d6276e7))
* add the App Asset Library ([#45](https://github.com/smoketurner/terraform-provider-apple/issues/45)) ([37fba68](https://github.com/smoketurner/terraform-provider-apple/commit/37fba68a2824107701cbda631161d80d75816905))
* add webhooks ([#34](https://github.com/smoketurner/terraform-provider-apple/issues/34)) ([81b1a68](https://github.com/smoketurner/terraform-provider-apple/commit/81b1a6857e95958c820d10b166e7124e233242ad))

## [0.2.0](https://github.com/smoketurner/terraform-provider-apple/compare/v0.1.0...v0.2.0) (2026-11-02)


### Features

* add TestFlight resources, actions and data sources ([#25](https://github.com/smoketurner/terraform-provider-apple/issues/25)) ([bc06e75](https://github.com/smoketurner/terraform-provider-apple/commit/bc06e7558175f6cd45c7fedd220480c2b5ba2508))
* add users and invitations ([#28](https://github.com/smoketurner/terraform-provider-apple/issues/28)) ([4f81aff](https://github.com/smoketurner/terraform-provider-apple/commit/4f81aff1c694402e56225c81b450f72f4ba9b567))

## 0.1.0 (2026-11-02)


### Features

* add code signing resources and data sources ([#23](https://github.com/smoketurner/terraform-provider-apple/issues/23)) ([0f9844d](https://github.com/smoketurner/terraform-provider-apple/commit/0f9844db4b5e9c04dfed25032653d0e9761d2379))
* scaffold provider with generated App Store Connect client ([#18](https://github.com/smoketurner/terraform-provider-apple/issues/18)) ([5465da4](https://github.com/smoketurner/terraform-provider-apple/commit/5465da48d7c17a756732fdcd48f97ae037dcd766))
