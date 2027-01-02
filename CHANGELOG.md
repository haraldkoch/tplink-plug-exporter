# Changelog

## [0.11.5](https://github.com/haraldkoch/tplink-plug-exporter/compare/v0.11.4...v0.11.5) (2027-01-02)


### Continuous Integration

* build release commits only once ([#221](https://github.com/haraldkoch/tplink-plug-exporter/issues/221)) ([ba18e00](https://github.com/haraldkoch/tplink-plug-exporter/commit/ba18e002c4d3135507c868e6f797f1ce1c19c60c))
* remove renovate trigger workflow ([#219](https://github.com/haraldkoch/tplink-plug-exporter/issues/219)) ([c8d1c5f](https://github.com/haraldkoch/tplink-plug-exporter/commit/c8d1c5fdfe63f01d4a1e92eed680708a801ba2d9))
* tighten workflow permissions and pin goreleaser ([#222](https://github.com/haraldkoch/tplink-plug-exporter/issues/222)) ([0dd35f6](https://github.com/haraldkoch/tplink-plug-exporter/commit/0dd35f6b8548fbbcd12c0634128d57d00b581f5e))


### Miscellaneous Chores

* **github-action:** update action jdx/mise-action (v5.7.1 → v5.8.0) ([#224](https://github.com/haraldkoch/tplink-plug-exporter/issues/224)) ([f685f97](https://github.com/haraldkoch/tplink-plug-exporter/commit/f685f97ecfe0caec1fefe519e53024c06357a529))
* **github-action:** update action zizmorcore/zizmor-action (v0.9.2 → v0.10.0) ([#226](https://github.com/haraldkoch/tplink-plug-exporter/issues/226)) ([1bca333](https://github.com/haraldkoch/tplink-plug-exporter/commit/1bca333263dfc082b0b717f640d3b7469cd496c1))
* **mise:** update tool github:oxc-project/oxc (0.84.0 → 0.85.0) ([#223](https://github.com/haraldkoch/tplink-plug-exporter/issues/223)) ([32c96f1](https://github.com/haraldkoch/tplink-plug-exporter/commit/32c96f11d3ffb2736178979eb8c69ebb0e2d22a6))
* **mise:** update tool zizmor (1.33.1 → 1.34.0) ([#225](https://github.com/haraldkoch/tplink-plug-exporter/issues/225)) ([65dcb97](https://github.com/haraldkoch/tplink-plug-exporter/commit/65dcb975b16a964643efe7e7ecdcf394a20bcf62))

## [0.11.4](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.11.3...v0.11.4) (2026-12-30)


### Miscellaneous Chores

* **release:** prefix release tags with v ([#218](https://github.com/haraldkoch/tplink-plug-exporter/issues/218)) ([f656ef2](https://github.com/haraldkoch/tplink-plug-exporter/commit/f656ef2bbb99dfc60bc80dd199ce3a4b4af84631))
* **release:** use the tag as the version in release binaries ([#216](https://github.com/haraldkoch/tplink-plug-exporter/issues/216)) ([5f6d91e](https://github.com/haraldkoch/tplink-plug-exporter/commit/5f6d91efbf75db717912983db61fb634c45a425f))

## [0.11.3](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.11.2...0.11.3) (2026-12-30)


### Bug Fixes

* log build version and commit at startup ([#215](https://github.com/haraldkoch/tplink-plug-exporter/issues/215)) ([f0fb1dc](https://github.com/haraldkoch/tplink-plug-exporter/commit/f0fb1dc3e0d4e1dc425dca1ecedd55108b0e2c79))


### Miscellaneous Chores

* **mise:** upgrade lockfile to format version 5 ([#214](https://github.com/haraldkoch/tplink-plug-exporter/issues/214)) ([665f66e](https://github.com/haraldkoch/tplink-plug-exporter/commit/665f66e1799515edf275814c49a8b92468784d21))
* **mise:** write build task output to bin/ ([#212](https://github.com/haraldkoch/tplink-plug-exporter/issues/212)) ([7a7c140](https://github.com/haraldkoch/tplink-plug-exporter/commit/7a7c1406ad775139b66810bd3abda17e7333fe5e))

## [0.11.2](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.11.1...0.11.2) (2026-12-30)


### Bug Fixes

* **release:** let GoReleaser upload release binaries ([#210](https://github.com/haraldkoch/tplink-plug-exporter/issues/210)) ([0a58f4d](https://github.com/haraldkoch/tplink-plug-exporter/commit/0a58f4d9dc685d6ff06fcc5a9729162420768e99))

## [0.11.1](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.11.0...0.11.1) (2026-12-30)


### Bug Fixes

* **kasa:** handle split and truncated plug responses ([#209](https://github.com/haraldkoch/tplink-plug-exporter/issues/209)) ([4e4f461](https://github.com/haraldkoch/tplink-plug-exporter/commit/4e4f46121d3cf5dff4cc35ba5ce60cd052458829))


### Miscellaneous Chores

* **github-action:** update action actions/create-github-app-token (v3.4.0 → v3.5.0) ([#203](https://github.com/haraldkoch/tplink-plug-exporter/issues/203)) ([ffaae03](https://github.com/haraldkoch/tplink-plug-exporter/commit/ffaae0343b877463663b3df0caa15790ad0f615f))
* **github-action:** update action crazy-max/ghaction-upx (v4.0.0 → v4.1.0) ([#186](https://github.com/haraldkoch/tplink-plug-exporter/issues/186)) ([c3fdff9](https://github.com/haraldkoch/tplink-plug-exporter/commit/c3fdff9f25c5a33446fbfca211742d3a611e40c2))
* **github-action:** update action docker/github-builder (v1.21.0 → v1.22.0) ([#201](https://github.com/haraldkoch/tplink-plug-exporter/issues/201)) ([b873062](https://github.com/haraldkoch/tplink-plug-exporter/commit/b8730625a578731e0e12ad9bfe43710e37709fd8))
* **github-action:** update action googleapis/release-please-action (v5.0.0 → v5.0.1) ([#192](https://github.com/haraldkoch/tplink-plug-exporter/issues/192)) ([ed5de2e](https://github.com/haraldkoch/tplink-plug-exporter/commit/ed5de2e6546aa243eaf17cf421055bdda97eae82))
* **github-action:** update action googleapis/release-please-action (v5.0.1 → v5.0.2) ([#194](https://github.com/haraldkoch/tplink-plug-exporter/issues/194)) ([306a351](https://github.com/haraldkoch/tplink-plug-exporter/commit/306a3517f6f8c42c609c72230c02be1df7cf0ec5))
* **github-action:** update action googleapis/release-please-action (v5.0.2 → v5.0.3) ([#199](https://github.com/haraldkoch/tplink-plug-exporter/issues/199)) ([63b443a](https://github.com/haraldkoch/tplink-plug-exporter/commit/63b443a6c07cc84a15dc991630c61f098e1cf64c))
* **github-action:** update action googleapis/release-please-action (v5.0.3 → v5.0.4) ([#204](https://github.com/haraldkoch/tplink-plug-exporter/issues/204)) ([215e5b0](https://github.com/haraldkoch/tplink-plug-exporter/commit/215e5b0f698c8daba7bb8f5b92bd570368b80e5f))
* **github-action:** update action jdx/mise-action (v5.5.0 → v5.6.0) ([#190](https://github.com/haraldkoch/tplink-plug-exporter/issues/190)) ([f0eb567](https://github.com/haraldkoch/tplink-plug-exporter/commit/f0eb5675245324649cf4393f55f0d533d8ec831b))
* **github-action:** update action jdx/mise-action (v5.6.0 → v5.6.1) ([#196](https://github.com/haraldkoch/tplink-plug-exporter/issues/196)) ([4d03597](https://github.com/haraldkoch/tplink-plug-exporter/commit/4d03597803c466c399a4b5212ed0f1e0b9fd7aec))
* **github-action:** update action jdx/mise-action (v5.6.1 → v5.6.2) ([#200](https://github.com/haraldkoch/tplink-plug-exporter/issues/200)) ([19fad92](https://github.com/haraldkoch/tplink-plug-exporter/commit/19fad92786910be376e160d9223efd2606516a1f))
* **github-action:** update action jdx/mise-action (v5.6.2 → v5.7.0) ([#206](https://github.com/haraldkoch/tplink-plug-exporter/issues/206)) ([b0e13e0](https://github.com/haraldkoch/tplink-plug-exporter/commit/b0e13e0736f25500e7d15f643a583dd98ec16722))
* **github-action:** update action jdx/mise-action (v5.7.0 → v5.7.1) ([#207](https://github.com/haraldkoch/tplink-plug-exporter/issues/207)) ([dadbb0e](https://github.com/haraldkoch/tplink-plug-exporter/commit/dadbb0e63364fbc1930aa04bc7eb32c5ce08ee67))
* **mise:** update tool github:oxc-project/oxc (0.81.0 → 0.82.0) ([#187](https://github.com/haraldkoch/tplink-plug-exporter/issues/187)) ([bdbd531](https://github.com/haraldkoch/tplink-plug-exporter/commit/bdbd53175a7050d787b7c82f16ac4b85eb935dc1))
* **mise:** update tool github:oxc-project/oxc (0.82.0 → 0.83.0) ([#198](https://github.com/haraldkoch/tplink-plug-exporter/issues/198)) ([4adba8e](https://github.com/haraldkoch/tplink-plug-exporter/commit/4adba8e14af6dbc8510e84c7f7f4422cf0d0f7c6))
* **mise:** update tool github:oxc-project/oxc (0.83.0 → 0.84.0) ([#205](https://github.com/haraldkoch/tplink-plug-exporter/issues/205)) ([f81d162](https://github.com/haraldkoch/tplink-plug-exporter/commit/f81d162769a51e8d8f1537ea43126efb3670d3e9))
* **mise:** update tool go (1.27.4 → 1.27.5) ([#191](https://github.com/haraldkoch/tplink-plug-exporter/issues/191)) ([bdc9be6](https://github.com/haraldkoch/tplink-plug-exporter/commit/bdc9be64051c44cc8501135f97898b4176fe605a))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.10.0 → v1.11.0) ([#188](https://github.com/haraldkoch/tplink-plug-exporter/issues/188)) ([4e35fa3](https://github.com/haraldkoch/tplink-plug-exporter/commit/4e35fa39e8c584db71b70f72b87543b497be8f2c))
* **mise:** update tool golangci-lint (2.15.0 → 2.16.0) ([#193](https://github.com/haraldkoch/tplink-plug-exporter/issues/193)) ([251d2d1](https://github.com/haraldkoch/tplink-plug-exporter/commit/251d2d19dfce82ec38107f74712c3f9bc7365512))
* **mise:** update tool lefthook (2.2.4 → 2.3.1) ([#184](https://github.com/haraldkoch/tplink-plug-exporter/issues/184)) ([7f7dd84](https://github.com/haraldkoch/tplink-plug-exporter/commit/7f7dd84259d36933909f88ade15277755d0b0e6b))
* **mise:** update tool lefthook (2.3.1 → 2.3.2) ([#189](https://github.com/haraldkoch/tplink-plug-exporter/issues/189)) ([920be3f](https://github.com/haraldkoch/tplink-plug-exporter/commit/920be3f6e8e296f26eee313b752e7cfde8df0a99))
* **mise:** update tool lefthook (2.3.2 → 2.3.3) ([#197](https://github.com/haraldkoch/tplink-plug-exporter/issues/197)) ([c37ec0b](https://github.com/haraldkoch/tplink-plug-exporter/commit/c37ec0b26171d487e4a8264630d4a2e4368dadf7))
* **mise:** update tool syft (1.57.2 → 1.58.0) ([#202](https://github.com/haraldkoch/tplink-plug-exporter/issues/202)) ([66a1a42](https://github.com/haraldkoch/tplink-plug-exporter/commit/66a1a4296c82b7f2ebdc2d0e469ed5d67c433908))
* **mise:** update tool yq (4.54.3 → 4.55.1) ([#195](https://github.com/haraldkoch/tplink-plug-exporter/issues/195)) ([8b8ec15](https://github.com/haraldkoch/tplink-plug-exporter/commit/8b8ec15183281152fb1b3f9ca05dc88827a9c429))

## [0.11.0](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.10.0...0.11.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* **mise:** Update tool oxfmt (0.74.0 ➔ 0.75.0) ([#155](https://github.com/haraldkoch/tplink-plug-exporter/issues/155))

### Features

* **mise:** Update tool oxfmt (0.74.0 ➔ 0.75.0) ([#155](https://github.com/haraldkoch/tplink-plug-exporter/issues/155)) ([5c57ddd](https://github.com/haraldkoch/tplink-plug-exporter/commit/5c57ddd9ea6a5c8eaaa9728f4ca0b46cd6d98145))


### Continuous Integration

* **github-action:** update action actions/create-github-app-token (v3.3.0 ➔ v3.4.0) ([#172](https://github.com/haraldkoch/tplink-plug-exporter/issues/172)) ([5f18b20](https://github.com/haraldkoch/tplink-plug-exporter/commit/5f18b2008c8812522849b2528d70684fb2e0597c))
* **github-action:** update action docker/github-builder (v1.18.0 ➔ v1.18.1) ([#151](https://github.com/haraldkoch/tplink-plug-exporter/issues/151)) ([82cbe1b](https://github.com/haraldkoch/tplink-plug-exporter/commit/82cbe1b0b504d20f5b5f8552466914d1a6ee55ca))
* **github-action:** update action docker/github-builder (v1.18.1 ➔ v1.19.0) ([#161](https://github.com/haraldkoch/tplink-plug-exporter/issues/161)) ([c219797](https://github.com/haraldkoch/tplink-plug-exporter/commit/c21979702176f0f01a7fd5483baefc25ff5a2a41))
* **github-action:** update action docker/github-builder (v1.19.0 ➔ v1.20.0) ([#176](https://github.com/haraldkoch/tplink-plug-exporter/issues/176)) ([c57a751](https://github.com/haraldkoch/tplink-plug-exporter/commit/c57a7512e4e2e8c6bda5710a07a14eb9aae32aef))
* **github-action:** update action jdx/mise-action (v5.2.0 ➔ v5.2.1) ([#153](https://github.com/haraldkoch/tplink-plug-exporter/issues/153)) ([64f7d85](https://github.com/haraldkoch/tplink-plug-exporter/commit/64f7d85a7220c4894322a6084864fe8069b9a662))
* **github-action:** update action jdx/mise-action (v5.2.1 ➔ v5.2.2) ([#154](https://github.com/haraldkoch/tplink-plug-exporter/issues/154)) ([ba4f1bd](https://github.com/haraldkoch/tplink-plug-exporter/commit/ba4f1bd27cd269e61efff771438d72592c6e8f2b))
* **github-action:** update action jdx/mise-action (v5.2.10 ➔ v5.3.0) ([#178](https://github.com/haraldkoch/tplink-plug-exporter/issues/178)) ([180b15b](https://github.com/haraldkoch/tplink-plug-exporter/commit/180b15bf5974460f8437a76329370f66037d36f7))
* **github-action:** update action jdx/mise-action (v5.2.2 ➔ v5.2.3) ([#156](https://github.com/haraldkoch/tplink-plug-exporter/issues/156)) ([999038d](https://github.com/haraldkoch/tplink-plug-exporter/commit/999038d399b79300f0e70311b8fb08432fd3ae31))
* **github-action:** update action jdx/mise-action (v5.2.3 ➔ v5.2.4) ([#157](https://github.com/haraldkoch/tplink-plug-exporter/issues/157)) ([81266f8](https://github.com/haraldkoch/tplink-plug-exporter/commit/81266f842b7cad561867f0ae09903f552b9c4665))
* **github-action:** update action jdx/mise-action (v5.2.4 ➔ v5.2.5) ([#160](https://github.com/haraldkoch/tplink-plug-exporter/issues/160)) ([8405d99](https://github.com/haraldkoch/tplink-plug-exporter/commit/8405d99c8697ff255e5b7c62c5eeef71b4b808ff))
* **github-action:** update action jdx/mise-action (v5.2.5 ➔ v5.2.6) ([#162](https://github.com/haraldkoch/tplink-plug-exporter/issues/162)) ([0fb5d38](https://github.com/haraldkoch/tplink-plug-exporter/commit/0fb5d382fbc09209f0ccec103cb0bdf3b20bb03e))
* **github-action:** update action jdx/mise-action (v5.2.6 ➔ v5.2.7) ([#167](https://github.com/haraldkoch/tplink-plug-exporter/issues/167)) ([75aa67c](https://github.com/haraldkoch/tplink-plug-exporter/commit/75aa67cd9b59a862fb0ee88c9742ade86fe88a93))
* **github-action:** update action jdx/mise-action (v5.2.7 ➔ v5.2.8) ([#169](https://github.com/haraldkoch/tplink-plug-exporter/issues/169)) ([f48b8ae](https://github.com/haraldkoch/tplink-plug-exporter/commit/f48b8ae51c10842b31cc98d28318940fae848b67))
* **github-action:** update action jdx/mise-action (v5.2.8 ➔ v5.2.9) ([#173](https://github.com/haraldkoch/tplink-plug-exporter/issues/173)) ([ad335e9](https://github.com/haraldkoch/tplink-plug-exporter/commit/ad335e99edabed8cb8e0c8d47f459be379449956))
* **github-action:** update action jdx/mise-action (v5.2.9 ➔ v5.2.10) ([#174](https://github.com/haraldkoch/tplink-plug-exporter/issues/174)) ([0c17965](https://github.com/haraldkoch/tplink-plug-exporter/commit/0c17965373487375343f3c7693957225ccc0c826))


### Miscellaneous Chores

* compress container with zstd instead of binary with upx ([520b8dd](https://github.com/haraldkoch/tplink-plug-exporter/commit/520b8dd2b47241001f593058894d086bc50eb160))
* **github-action:** update action docker/github-builder (v1.20.0 → v1.21.0) ([#182](https://github.com/haraldkoch/tplink-plug-exporter/issues/182)) ([c5c53fc](https://github.com/haraldkoch/tplink-plug-exporter/commit/c5c53fcc3bb603571746f27d35cddeaf07040ffe))
* **github-action:** update action jdx/mise-action (v5.3.0 → v5.4.0) ([#180](https://github.com/haraldkoch/tplink-plug-exporter/issues/180)) ([e623659](https://github.com/haraldkoch/tplink-plug-exporter/commit/e6236591f3145d9e4352d581aebf2933baf3747f))
* **github-action:** update action jdx/mise-action (v5.4.0 → v5.5.0) ([#183](https://github.com/haraldkoch/tplink-plug-exporter/issues/183)) ([db077bb](https://github.com/haraldkoch/tplink-plug-exporter/commit/db077bb1e542487d593694ca09df88600e6f84fa))
* **mise:** update tool github:oxc-project/oxc (0.80.0 → 0.81.0) ([#181](https://github.com/haraldkoch/tplink-plug-exporter/issues/181)) ([314c00b](https://github.com/haraldkoch/tplink-plug-exporter/commit/314c00b917cd37b85da948f5e8736418d9de82e2))
* **mise:** update tool go (1.27.3 ➔ 1.27.4) ([#168](https://github.com/haraldkoch/tplink-plug-exporter/issues/168)) ([266857f](https://github.com/haraldkoch/tplink-plug-exporter/commit/266857f7feda982710a112f8cd0af59cd04da143))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.9.0 ➔ v1.10.0) ([#171](https://github.com/haraldkoch/tplink-plug-exporter/issues/171)) ([cc78625](https://github.com/haraldkoch/tplink-plug-exporter/commit/cc7862521f052bdf7e82e5a16812b121ed8a297c))
* **mise:** update tool lefthook (2.2.2 ➔ 2.2.3) ([#177](https://github.com/haraldkoch/tplink-plug-exporter/issues/177)) ([734b64d](https://github.com/haraldkoch/tplink-plug-exporter/commit/734b64da0be75cd7e79ccbc72607f143fb74ebb5))
* **mise:** update tool lefthook (2.2.3 ➔ 2.2.4) ([#179](https://github.com/haraldkoch/tplink-plug-exporter/issues/179)) ([01e4c23](https://github.com/haraldkoch/tplink-plug-exporter/commit/01e4c23555c9319dd3b3f5d6e1a5432e808304a1))
* **mise:** update tool syft (1.55.0 ➔ 1.56.0) ([#158](https://github.com/haraldkoch/tplink-plug-exporter/issues/158)) ([95b1894](https://github.com/haraldkoch/tplink-plug-exporter/commit/95b1894f50821853299834e6ef19252a5a7069b7))
* **mise:** update tool syft (1.56.0 ➔ 1.57.0) ([#163](https://github.com/haraldkoch/tplink-plug-exporter/issues/163)) ([3d8a270](https://github.com/haraldkoch/tplink-plug-exporter/commit/3d8a2709e17a5fc998bd58debd14be0a8b3d76f7))
* **mise:** update tool syft (1.57.0 ➔ 1.57.1) ([#166](https://github.com/haraldkoch/tplink-plug-exporter/issues/166)) ([d95c94e](https://github.com/haraldkoch/tplink-plug-exporter/commit/d95c94e103b89d978cc9f5af7d6c1c89af2e3abd))
* **mise:** update tool syft (1.57.1 ➔ 1.57.2) ([#170](https://github.com/haraldkoch/tplink-plug-exporter/issues/170)) ([222be9f](https://github.com/haraldkoch/tplink-plug-exporter/commit/222be9f8f829fa4bc637424f81c8233865436abb))
* **mise:** update tool yq (4.54.1 ➔ 4.54.2) ([#164](https://github.com/haraldkoch/tplink-plug-exporter/issues/164)) ([7d1c0d4](https://github.com/haraldkoch/tplink-plug-exporter/commit/7d1c0d47073d792e4d91964d554bff593e3b57f9))
* **mise:** update tool yq (4.54.2 ➔ 4.54.3) ([#165](https://github.com/haraldkoch/tplink-plug-exporter/issues/165)) ([3d26fb3](https://github.com/haraldkoch/tplink-plug-exporter/commit/3d26fb3237347f91e023a28a733980248f7b760d))
* **mise:** update tool zizmor (1.31.1 ➔ 1.32.0) ([#159](https://github.com/haraldkoch/tplink-plug-exporter/issues/159)) ([540dee3](https://github.com/haraldkoch/tplink-plug-exporter/commit/540dee30d0ed6eade3f897bfce50ba9994e0d4b3))
* **mise:** update tool zizmor (1.32.0 ➔ 1.33.1) ([#175](https://github.com/haraldkoch/tplink-plug-exporter/issues/175)) ([8ba08c6](https://github.com/haraldkoch/tplink-plug-exporter/commit/8ba08c6ab168798c41d84c6636c7997e48296a92))
* re-add syft ([373afd9](https://github.com/haraldkoch/tplink-plug-exporter/commit/373afd968b47355add8e2b110bc17c73a77310c2))
* switch to .github config for renovate ([dea7b80](https://github.com/haraldkoch/tplink-plug-exporter/commit/dea7b801fbe1af296a0bcba7c66d42ebc40f82a2))
* update ci workflow to use zizmor not actionlint ([f0d3dbe](https://github.com/haraldkoch/tplink-plug-exporter/commit/f0d3dbe7212716c552b7f2722c81ab28e5e2b5cf))

## [0.10.0](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.9.0...0.10.0) (2026-10-21)


### ⚠ BREAKING CHANGES

* **mise:** Update tool oxfmt (0.73.0 ➔ 0.74.0) ([#149](https://github.com/haraldkoch/tplink-plug-exporter/issues/149))
* **mise:** Update tool oxfmt (0.72.0 ➔ 0.73.0) ([#140](https://github.com/haraldkoch/tplink-plug-exporter/issues/140))

### Features

* **mise:** Update tool oxfmt (0.72.0 ➔ 0.73.0) ([#140](https://github.com/haraldkoch/tplink-plug-exporter/issues/140)) ([379dc2c](https://github.com/haraldkoch/tplink-plug-exporter/commit/379dc2cf00e8a390d5341eb5d0ab56809a78a404))
* **mise:** Update tool oxfmt (0.73.0 ➔ 0.74.0) ([#149](https://github.com/haraldkoch/tplink-plug-exporter/issues/149)) ([80e5bf9](https://github.com/haraldkoch/tplink-plug-exporter/commit/80e5bf912e2382293ad83fc3456169e676aec965))


### Continuous Integration

* **github-action:** update action actions/create-github-app-token (v3.2.0 ➔ v3.3.0) ([#138](https://github.com/haraldkoch/tplink-plug-exporter/issues/138)) ([8a177e3](https://github.com/haraldkoch/tplink-plug-exporter/commit/8a177e34bcd9a7a26a4e195a5572033f5a2ef788))
* **github-action:** update action docker/github-builder (v1.17.0 ➔ v1.18.0) ([#147](https://github.com/haraldkoch/tplink-plug-exporter/issues/147)) ([76b22fa](https://github.com/haraldkoch/tplink-plug-exporter/commit/76b22fac56207f9e987dfc2901dd21dd87abf06b))
* **github-action:** update action goreleaser/goreleaser-action (v7.2.3 ➔ v7.3.0) ([#143](https://github.com/haraldkoch/tplink-plug-exporter/issues/143)) ([13640fb](https://github.com/haraldkoch/tplink-plug-exporter/commit/13640fb9dfee7ffe9f9a3a8f04babc4a0d0fd9ba))
* **github-action:** update action jdx/mise-action (v5.1.1 ➔ v5.1.2) ([#142](https://github.com/haraldkoch/tplink-plug-exporter/issues/142)) ([5d38125](https://github.com/haraldkoch/tplink-plug-exporter/commit/5d38125fae3bea437b5d03b58b2d56f63f5615de))
* **github-action:** update action jdx/mise-action (v5.1.2 ➔ v5.2.0) ([#146](https://github.com/haraldkoch/tplink-plug-exporter/issues/146)) ([6c491c7](https://github.com/haraldkoch/tplink-plug-exporter/commit/6c491c74095bc939e9b3b88987855ebfd6ae8b34))


### Miscellaneous Chores

* **mise:** lock file maintenance tool ([#137](https://github.com/haraldkoch/tplink-plug-exporter/issues/137)) ([fe009ce](https://github.com/haraldkoch/tplink-plug-exporter/commit/fe009ce0cb061950a6250eaa100f96e08fd8a371))
* **mise:** update tool go (1.27.2 ➔ 1.27.3) ([#150](https://github.com/haraldkoch/tplink-plug-exporter/issues/150)) ([5dae69c](https://github.com/haraldkoch/tplink-plug-exporter/commit/5dae69c7ec52a05e6ca8ebe9dce954d62806dc4d))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.8.0 ➔ v1.9.0) ([#135](https://github.com/haraldkoch/tplink-plug-exporter/issues/135)) ([6dd4d6f](https://github.com/haraldkoch/tplink-plug-exporter/commit/6dd4d6fdd40fe491c9355b54db5cf61e8626523d))
* **mise:** update tool golangci-lint (2.14.0 ➔ 2.15.0) ([#145](https://github.com/haraldkoch/tplink-plug-exporter/issues/145)) ([0b1f5b7](https://github.com/haraldkoch/tplink-plug-exporter/commit/0b1f5b738d4e6203b8fff1033ee3162375f0faa2))
* **mise:** update tool lefthook (2.2.1 ➔ 2.2.2) ([#139](https://github.com/haraldkoch/tplink-plug-exporter/issues/139)) ([374b7a0](https://github.com/haraldkoch/tplink-plug-exporter/commit/374b7a008bc8d767665d8b088831b093d353747e))
* **mise:** update tool syft (1.54.1 ➔ 1.55.0) ([#148](https://github.com/haraldkoch/tplink-plug-exporter/issues/148)) ([14aefbf](https://github.com/haraldkoch/tplink-plug-exporter/commit/14aefbfc130641662a4b50521c8e19627fd1a6e5))
* **mise:** update tool zizmor (1.30.1 ➔ 1.31.0) ([#141](https://github.com/haraldkoch/tplink-plug-exporter/issues/141)) ([678269b](https://github.com/haraldkoch/tplink-plug-exporter/commit/678269b7a2a5dbe0638fe03c8de4efbef3c0676f))
* **mise:** update tool zizmor (1.31.0 ➔ 1.31.1) ([#144](https://github.com/haraldkoch/tplink-plug-exporter/issues/144)) ([fef3352](https://github.com/haraldkoch/tplink-plug-exporter/commit/fef335244e50139b583e706bd6a3d30de01b670b))

## [0.9.0](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.8.0...0.9.0) (2026-10-08)


### ⚠ BREAKING CHANGES

* **mise:** Update tool oxfmt (0.71.0 ➔ 0.72.0) ([#127](https://github.com/haraldkoch/tplink-plug-exporter/issues/127))
* **mise:** Update tool oxfmt (0.70.0 ➔ 0.71.0) ([#119](https://github.com/haraldkoch/tplink-plug-exporter/issues/119))
* **github-action:** Update action jdx/mise-action (v4.3.0 ➔ v5.0.0) ([#120](https://github.com/haraldkoch/tplink-plug-exporter/issues/120))
* **github-action:** Update action ubuntu (24.04 ➔ 26.04) ([#116](https://github.com/haraldkoch/tplink-plug-exporter/issues/116))
* **mise:** Update tool oxfmt (0.68.0 ➔ 0.70.0) ([#117](https://github.com/haraldkoch/tplink-plug-exporter/issues/117))
* **mise:** Update tool oxfmt (0.67.0 ➔ 0.68.0) ([#114](https://github.com/haraldkoch/tplink-plug-exporter/issues/114))
* **mise:** Update tool oxfmt (0.66.0 ➔ 0.67.0) ([#109](https://github.com/haraldkoch/tplink-plug-exporter/issues/109))

### Features

* **deps:** update module github.com/prometheus/client_golang (v1.24.1 ➔ v1.25.0) ([#134](https://github.com/haraldkoch/tplink-plug-exporter/issues/134)) ([c0a214c](https://github.com/haraldkoch/tplink-plug-exporter/commit/c0a214c70db40cd3d04147535269f9be85b4adb4))
* **mise:** Update tool oxfmt (0.66.0 ➔ 0.67.0) ([#109](https://github.com/haraldkoch/tplink-plug-exporter/issues/109)) ([4f0eaf1](https://github.com/haraldkoch/tplink-plug-exporter/commit/4f0eaf147fc488ab1b7665eb2032e773148a886e))
* **mise:** Update tool oxfmt (0.67.0 ➔ 0.68.0) ([#114](https://github.com/haraldkoch/tplink-plug-exporter/issues/114)) ([83bcd95](https://github.com/haraldkoch/tplink-plug-exporter/commit/83bcd954736cf20b35fb1c5fda7e0d89620068fc))
* **mise:** Update tool oxfmt (0.68.0 ➔ 0.70.0) ([#117](https://github.com/haraldkoch/tplink-plug-exporter/issues/117)) ([2725770](https://github.com/haraldkoch/tplink-plug-exporter/commit/2725770c5ff296ec62c6f45c24c9ff7f9823a3d9))
* **mise:** Update tool oxfmt (0.70.0 ➔ 0.71.0) ([#119](https://github.com/haraldkoch/tplink-plug-exporter/issues/119)) ([c7b60df](https://github.com/haraldkoch/tplink-plug-exporter/commit/c7b60df97fd4e4c150ee89abe17aa67d69dbb2d7))
* **mise:** Update tool oxfmt (0.71.0 ➔ 0.72.0) ([#127](https://github.com/haraldkoch/tplink-plug-exporter/issues/127)) ([578db96](https://github.com/haraldkoch/tplink-plug-exporter/commit/578db9675590095fb34b2fdf7c8ed0beab18d9f6))


### Continuous Integration

* **github-action:** Update action jdx/mise-action (v4.3.0 ➔ v5.0.0) ([#120](https://github.com/haraldkoch/tplink-plug-exporter/issues/120)) ([9ce6fb3](https://github.com/haraldkoch/tplink-plug-exporter/commit/9ce6fb305798250e1264dec11a3096576f82a32d))
* **github-action:** update action jdx/mise-action (v5.0.0 ➔ v5.0.1) ([#125](https://github.com/haraldkoch/tplink-plug-exporter/issues/125)) ([c835f75](https://github.com/haraldkoch/tplink-plug-exporter/commit/c835f759061264ac7c5594df4bd1107b61b7e2a2))
* **github-action:** update action jdx/mise-action (v5.0.1 ➔ v5.1.0) ([#129](https://github.com/haraldkoch/tplink-plug-exporter/issues/129)) ([f2b88d0](https://github.com/haraldkoch/tplink-plug-exporter/commit/f2b88d087f758cdc4b71d8b7f0af7c45e620402b))
* **github-action:** update action jdx/mise-action (v5.1.0 ➔ v5.1.1) ([#130](https://github.com/haraldkoch/tplink-plug-exporter/issues/130)) ([5237e86](https://github.com/haraldkoch/tplink-plug-exporter/commit/5237e86f332d0bf429f3b8821beaa53ab02b3674))
* **github-action:** Update action ubuntu (24.04 ➔ 26.04) ([#116](https://github.com/haraldkoch/tplink-plug-exporter/issues/116)) ([481f619](https://github.com/haraldkoch/tplink-plug-exporter/commit/481f61996f55d446dcfd51916d35604a7f5f2c41))


### Miscellaneous Chores

* **mise:** update tool go (1.27.1 ➔ 1.27.2) ([#133](https://github.com/haraldkoch/tplink-plug-exporter/issues/133)) ([9fa134b](https://github.com/haraldkoch/tplink-plug-exporter/commit/9fa134bb3790f8006b78f5c4e513477f30fe89ed))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.7.0 ➔ v1.8.0) ([#111](https://github.com/haraldkoch/tplink-plug-exporter/issues/111)) ([3243747](https://github.com/haraldkoch/tplink-plug-exporter/commit/3243747feb751eff9937a3400bf28ce567c1778f))
* **mise:** update tool golangci-lint (2.13.2 ➔ 2.14.0) ([#118](https://github.com/haraldkoch/tplink-plug-exporter/issues/118)) ([50b93c6](https://github.com/haraldkoch/tplink-plug-exporter/commit/50b93c61069b30223892b638d217f0092b730e13))
* **mise:** update tool lefthook (2.1.12 ➔ 2.1.14) ([#113](https://github.com/haraldkoch/tplink-plug-exporter/issues/113)) ([21c5ab3](https://github.com/haraldkoch/tplink-plug-exporter/commit/21c5ab3faf01546759215d84268d7e66de1cac62))
* **mise:** update tool lefthook (2.1.14 ➔ 2.1.15) ([#122](https://github.com/haraldkoch/tplink-plug-exporter/issues/122)) ([e2737cc](https://github.com/haraldkoch/tplink-plug-exporter/commit/e2737ccf1466f34e29f3285ff985192e657403bf))
* **mise:** update tool lefthook (2.1.15 ➔ 2.1.16) ([#123](https://github.com/haraldkoch/tplink-plug-exporter/issues/123)) ([8a0681f](https://github.com/haraldkoch/tplink-plug-exporter/commit/8a0681f7a66955145de8578d9b87f2978aac5166))
* **mise:** update tool lefthook (2.1.16 ➔ 2.1.17) ([#126](https://github.com/haraldkoch/tplink-plug-exporter/issues/126)) ([8e4f198](https://github.com/haraldkoch/tplink-plug-exporter/commit/8e4f19814bab37fc3ce3c7ff3321dd15f326fbb4))
* **mise:** update tool lefthook (2.1.17 ➔ 2.2.0) ([#131](https://github.com/haraldkoch/tplink-plug-exporter/issues/131)) ([f5f6ead](https://github.com/haraldkoch/tplink-plug-exporter/commit/f5f6ead6c923cbdfd4c213e085e0a9c96542bffd))
* **mise:** update tool lefthook (2.2.0 ➔ 2.2.1) ([#132](https://github.com/haraldkoch/tplink-plug-exporter/issues/132)) ([e12ad75](https://github.com/haraldkoch/tplink-plug-exporter/commit/e12ad758bff7674f6eee3222c517999de4aa69ec))
* **mise:** update tool syft (1.51.1 ➔ 1.52.0) ([#115](https://github.com/haraldkoch/tplink-plug-exporter/issues/115)) ([8aa1bc2](https://github.com/haraldkoch/tplink-plug-exporter/commit/8aa1bc24d4377c4d8f46097667f441a6d1211b46))
* **mise:** update tool syft (1.52.0 ➔ 1.54.0) ([#124](https://github.com/haraldkoch/tplink-plug-exporter/issues/124)) ([4a601ec](https://github.com/haraldkoch/tplink-plug-exporter/commit/4a601ec8ef4bb01b44213bd83b4f690617831dbc))
* **mise:** update tool syft (1.54.0 ➔ 1.54.1) ([#128](https://github.com/haraldkoch/tplink-plug-exporter/issues/128)) ([e47a657](https://github.com/haraldkoch/tplink-plug-exporter/commit/e47a657fcd15883114a6500211d58a8d969d261f))
* **mise:** update tool yq (4.53.6 ➔ 4.54.1) ([#121](https://github.com/haraldkoch/tplink-plug-exporter/issues/121)) ([cf46b1b](https://github.com/haraldkoch/tplink-plug-exporter/commit/cf46b1b7253cdcf100f40b1723a46cc87afd0e92))
* **mise:** update tool zizmor (1.30.0 ➔ 1.30.1) ([#112](https://github.com/haraldkoch/tplink-plug-exporter/issues/112)) ([b7edfba](https://github.com/haraldkoch/tplink-plug-exporter/commit/b7edfbacdbff26c7c205f2a973adf1dec97d2ae0))
* **mise:** update tool zizmor (1.30.0 ➔ 1.30.1) ([#112](https://github.com/haraldkoch/tplink-plug-exporter/issues/112)) ([62baeda](https://github.com/haraldkoch/tplink-plug-exporter/commit/62baeda1d18c8318ff7f7b30b7b28b495b90a825))
* work around actionlint error ([815f68b](https://github.com/haraldkoch/tplink-plug-exporter/commit/815f68b00185b3949397e35d1a75846d13d27c11))

## [0.8.0](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.7.1...0.8.0) (2026-09-01)


### ⚠ BREAKING CHANGES

* **mise:** Update tool oxfmt (0.65.0 ➔ 0.66.0) ([#107](https://github.com/haraldkoch/tplink-plug-exporter/issues/107))
* **mise:** Update tool oxfmt (0.64.0 ➔ 0.65.0) ([#100](https://github.com/haraldkoch/tplink-plug-exporter/issues/100))

### Features

* **mise:** Update tool oxfmt (0.64.0 ➔ 0.65.0) ([#100](https://github.com/haraldkoch/tplink-plug-exporter/issues/100)) ([eea5c72](https://github.com/haraldkoch/tplink-plug-exporter/commit/eea5c72ccb500f8c03fc7e487c7acfacf559bf3f))
* **mise:** Update tool oxfmt (0.65.0 ➔ 0.66.0) ([#107](https://github.com/haraldkoch/tplink-plug-exporter/issues/107)) ([a072b43](https://github.com/haraldkoch/tplink-plug-exporter/commit/a072b430d08892ccb6e18def9ee19ba4cee6a5c6))


### Bug Fixes

* **deps:** update module github.com/sirupsen/logrus (v1.10.1 ➔ v1.10.2) ([#101](https://github.com/haraldkoch/tplink-plug-exporter/issues/101)) ([0262f23](https://github.com/haraldkoch/tplink-plug-exporter/commit/0262f2322d01c57010077a66282811cbb862573a))


### Continuous Integration

* **github-action:** update action docker/github-builder (v1.16.0 ➔ v1.17.0) ([#97](https://github.com/haraldkoch/tplink-plug-exporter/issues/97)) ([01299c9](https://github.com/haraldkoch/tplink-plug-exporter/commit/01299c91fd2ce3f3922e7673acfbc86bca36e3a2))
* **github-action:** update action jdx/mise-action (v4.2.5 ➔ v4.3.0) ([#105](https://github.com/haraldkoch/tplink-plug-exporter/issues/105)) ([d1346a5](https://github.com/haraldkoch/tplink-plug-exporter/commit/d1346a580e75b3a65aa55e307eb1d0e86c96e3e3))
* **github-action:** update action renovatebot/github-action (v46.2.2 ➔ v46.2.3) ([#98](https://github.com/haraldkoch/tplink-plug-exporter/issues/98)) ([86afe1f](https://github.com/haraldkoch/tplink-plug-exporter/commit/86afe1fa0949f1419a82e4e7eb6ae1b954a6ac1c))
* **github-action:** update action renovatebot/github-action (v46.2.3 ➔ v46.2.4) ([#99](https://github.com/haraldkoch/tplink-plug-exporter/issues/99)) ([71444b9](https://github.com/haraldkoch/tplink-plug-exporter/commit/71444b986fdab282d1c327ead03905634fbd7e30))
* use shared renovate workflow ([cc87cd7](https://github.com/haraldkoch/tplink-plug-exporter/commit/cc87cd76bf074f6ecf660537ba7312049e6673c0))


### Miscellaneous Chores

* **mise:** update tool go (1.27.0 ➔ 1.27.1) ([#108](https://github.com/haraldkoch/tplink-plug-exporter/issues/108)) ([854916e](https://github.com/haraldkoch/tplink-plug-exporter/commit/854916ea2c4881d33f10dcb80c2ae341fada9637))
* **mise:** update tool golangci-lint (2.13.0 ➔ 2.13.1) ([#94](https://github.com/haraldkoch/tplink-plug-exporter/issues/94)) ([1d3ba44](https://github.com/haraldkoch/tplink-plug-exporter/commit/1d3ba44fa7b7ac76e1bf59ee6e74aceb9b161948))
* **mise:** update tool golangci-lint (2.13.1 ➔ 2.13.2) ([#103](https://github.com/haraldkoch/tplink-plug-exporter/issues/103)) ([2095586](https://github.com/haraldkoch/tplink-plug-exporter/commit/209558639759c9868c4da2c33c8496951cd2fbef))
* **mise:** update tool lefthook (2.1.10 ➔ 2.1.11) ([#96](https://github.com/haraldkoch/tplink-plug-exporter/issues/96)) ([07f5549](https://github.com/haraldkoch/tplink-plug-exporter/commit/07f55491b5d02b9719703e0cfff87c5f0f6b361b))
* **mise:** update tool lefthook (2.1.11 ➔ 2.1.12) ([#104](https://github.com/haraldkoch/tplink-plug-exporter/issues/104)) ([f8c1273](https://github.com/haraldkoch/tplink-plug-exporter/commit/f8c12732afb7813fe694a28358d4a5fda968cfeb))
* **mise:** update tool syft (1.51.0 ➔ 1.51.1) ([#102](https://github.com/haraldkoch/tplink-plug-exporter/issues/102)) ([eb86277](https://github.com/haraldkoch/tplink-plug-exporter/commit/eb8627711128781b7850beddbf97dff154c53972))
* **mise:** update tool zizmor (1.29.0 ➔ 1.30.0) ([#106](https://github.com/haraldkoch/tplink-plug-exporter/issues/106)) ([53c4a76](https://github.com/haraldkoch/tplink-plug-exporter/commit/53c4a76725a31dd47849bdeaa2a4d285c1e22f3c))
* **release:** 0.7.1 ([#92](https://github.com/haraldkoch/tplink-plug-exporter/issues/92)) ([b981702](https://github.com/haraldkoch/tplink-plug-exporter/commit/b981702da795762241c08b7cf992d5dd1cfad4c7))

## [0.7.1](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.7.0...0.7.1) (2026-08-20)


### Miscellaneous Chores

* **mise:** update tool go (1.26.7 ➔ 1.27.0) ([#88](https://github.com/haraldkoch/tplink-plug-exporter/issues/88)) ([1c6a7fe](https://github.com/haraldkoch/tplink-plug-exporter/commit/1c6a7feb64e785aaeaf910831c8fba0dd380b39e))
* **mise:** update tool golangci-lint (2.12.2 ➔ 2.13.0) ([#89](https://github.com/haraldkoch/tplink-plug-exporter/issues/89)) ([18012ed](https://github.com/haraldkoch/tplink-plug-exporter/commit/18012edfd72661022089116c8ec82b9824a3c548))
* **mise:** update tool yq (4.53.4 ➔ 4.53.6) ([#90](https://github.com/haraldkoch/tplink-plug-exporter/issues/90)) ([eeb0669](https://github.com/haraldkoch/tplink-plug-exporter/commit/eeb06697f067499a8559bb8c99722dfcaf81070c))

## [0.7.0](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.6.1...0.7.0) (2026-08-19)


### ⚠ BREAKING CHANGES

* **mise:** Update tool oxfmt (0.63.0 ➔ 0.64.0) ([#83](https://github.com/haraldkoch/tplink-plug-exporter/issues/83))

### Features

* **mise:** Update tool oxfmt (0.63.0 ➔ 0.64.0) ([#83](https://github.com/haraldkoch/tplink-plug-exporter/issues/83)) ([411f24c](https://github.com/haraldkoch/tplink-plug-exporter/commit/411f24c2987e4d888e70c91ace36cb962b148c2c))


### Bug Fixes

* **deps:** update module github.com/sirupsen/logrus (v1.10.0 ➔ v1.10.1) ([#85](https://github.com/haraldkoch/tplink-plug-exporter/issues/85)) ([b1a3e49](https://github.com/haraldkoch/tplink-plug-exporter/commit/b1a3e493f74a170f0db8bff5f8fd4996d2d7bb83))


### Miscellaneous Chores

* **mise:** update tool go (1.26.6 ➔ 1.26.7) ([#86](https://github.com/haraldkoch/tplink-plug-exporter/issues/86)) ([c04e4d7](https://github.com/haraldkoch/tplink-plug-exporter/commit/c04e4d738c5574d39173d9420ac6afe63e3c22a7))
* **mise:** update tool yq (4.53.3 ➔ 4.53.4) ([#84](https://github.com/haraldkoch/tplink-plug-exporter/issues/84)) ([7112b56](https://github.com/haraldkoch/tplink-plug-exporter/commit/7112b5697ce0a8b6dc9e5bc0977093bf7de349d1))

## [0.6.1](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.6.0...0.6.1) (2026-08-16)


### Continuous Integration

* **github-action:** update action jdx/mise-action (v4.2.4 ➔ v4.2.5) ([#81](https://github.com/haraldkoch/tplink-plug-exporter/issues/81)) ([aec8dcd](https://github.com/haraldkoch/tplink-plug-exporter/commit/aec8dcd37f8dc1a137a359021877234c909be2b7))

## [0.6.0](https://github.com/haraldkoch/tplink-plug-exporter/compare/0.5.2...0.6.0) (2026-08-14)


### ⚠ BREAKING CHANGES

* **github-action:** Update action actions/setup-go (v6.5.0 ➔ v7.0.0) ([#63](https://github.com/haraldkoch/tplink-plug-exporter/issues/63))
* **github-action:** Update action actions/checkout (v6.0.3 ➔ v7.0.0) ([#56](https://github.com/haraldkoch/tplink-plug-exporter/issues/56))
* **github-action:** Update actions/create-github-app-token ( v2.2.2 → v3.0.0 ) ([#29](https://github.com/haraldkoch/tplink-plug-exporter/issues/29))
* **github-action:** Update actions/upload-artifact ( v6.0.0 → v7.0.0 ) ([#25](https://github.com/haraldkoch/tplink-plug-exporter/issues/25))
* **github-action:** Update goreleaser/goreleaser-action ( v6 → v7 ) ([#22](https://github.com/haraldkoch/tplink-plug-exporter/issues/22))
* **github-action:** Update renovatebot/github-action ( v44.2.6 → v46.0.0 ) ([#13](https://github.com/haraldkoch/tplink-plug-exporter/issues/13))

### Features

* add deviceId to all metrics, add kasa_metadata ([2437246](https://github.com/haraldkoch/tplink-plug-exporter/commit/24372466450de07cd66c4c0bd79a723627bd9a86))
* allows to bind on localhost or specific IP address ([#11](https://github.com/haraldkoch/tplink-plug-exporter/issues/11)) ([7a47935](https://github.com/haraldkoch/tplink-plug-exporter/commit/7a47935d6931a02b60380d519eddc734759217e1))
* **container:** update alpine ( 3.12.1 → 3.23.3 ) ([#3](https://github.com/haraldkoch/tplink-plug-exporter/issues/3)) ([d09ceb3](https://github.com/haraldkoch/tplink-plug-exporter/commit/d09ceb3c8b3c0d9a1a7f816b9b6c0d503ed67291))
* **container:** update golang ( 1.18 → 1.25 ) ([#4](https://github.com/haraldkoch/tplink-plug-exporter/issues/4)) ([3eb11da](https://github.com/haraldkoch/tplink-plug-exporter/commit/3eb11dad706a164eefa7dfb162bfb8c4b5cabc11))
* **container:** update golang ( 1.25 → 1.26 ) ([#18](https://github.com/haraldkoch/tplink-plug-exporter/issues/18)) ([58dfa83](https://github.com/haraldkoch/tplink-plug-exporter/commit/58dfa838512bb6830080e7515b3e00e7b9f17a35))
* **container:** update image alpine (3.23.4 ➔ 3.24.0) ([#54](https://github.com/haraldkoch/tplink-plug-exporter/issues/54)) ([02590bf](https://github.com/haraldkoch/tplink-plug-exporter/commit/02590bfeda55a34b1f616c9c85fd623290bb1630))
* **deps:** update module github.com/prometheus/client_golang (v1.23.2 ➔ v1.24.0) ([#66](https://github.com/haraldkoch/tplink-plug-exporter/issues/66)) ([ea2a777](https://github.com/haraldkoch/tplink-plug-exporter/commit/ea2a777d853d8086b6041d6dde01d5109ce95adb))
* **deps:** update module github.com/sirupsen/logrus (v1.9.4 ➔ v1.10.0) ([#73](https://github.com/haraldkoch/tplink-plug-exporter/issues/73)) ([36b7d02](https://github.com/haraldkoch/tplink-plug-exporter/commit/36b7d0244bdc90de7661886dd673c17edc28adf6))
* **github-action:** Update actions/create-github-app-token ( v2.2.2 → v3.0.0 ) ([#29](https://github.com/haraldkoch/tplink-plug-exporter/issues/29)) ([4fac20c](https://github.com/haraldkoch/tplink-plug-exporter/commit/4fac20cbd2022bbf2825efef78bbb2138e4c4f44))
* **github-action:** update actions/create-github-app-token ( v3.0.0 → v3.1.0 ) ([#36](https://github.com/haraldkoch/tplink-plug-exporter/issues/36)) ([dbe685f](https://github.com/haraldkoch/tplink-plug-exporter/commit/dbe685fdc806bb25ddd7396595b906aa2b7c0275))
* **github-action:** update actions/create-github-app-token ( v3.1.1 → v3.2.0 ) ([#47](https://github.com/haraldkoch/tplink-plug-exporter/issues/47)) ([74bbad3](https://github.com/haraldkoch/tplink-plug-exporter/commit/74bbad3a0a44263467c298e8a91f949db2654b3e))
* **github-action:** update actions/setup-go ( v6.0.0 → v6.4.0 ) ([#49](https://github.com/haraldkoch/tplink-plug-exporter/issues/49)) ([b63d2b6](https://github.com/haraldkoch/tplink-plug-exporter/commit/b63d2b6e2193fecd6c3289a8999d87fca5b4c8b3))
* **github-action:** Update actions/upload-artifact ( v6.0.0 → v7.0.0 ) ([#25](https://github.com/haraldkoch/tplink-plug-exporter/issues/25)) ([a1d5c03](https://github.com/haraldkoch/tplink-plug-exporter/commit/a1d5c033e46823d117cd95d2537c5c6b9b279bdf))
* **github-action:** update go ( 1.18.10 → 1.25.5 ) ([d6f3d67](https://github.com/haraldkoch/tplink-plug-exporter/commit/d6f3d6758d2dee5d18cbda91b66ab355977f09ac))
* **github-action:** update go ( 1.25.7 → 1.26.0 ) ([#19](https://github.com/haraldkoch/tplink-plug-exporter/issues/19)) ([2783782](https://github.com/haraldkoch/tplink-plug-exporter/commit/2783782d8243b0983fa63cdf75fb699f78e35700))
* **github-action:** Update goreleaser/goreleaser-action ( v6 → v7 ) ([#22](https://github.com/haraldkoch/tplink-plug-exporter/issues/22)) ([d7dd956](https://github.com/haraldkoch/tplink-plug-exporter/commit/d7dd9560d1ee88feead23108d9f483f59b831613))
* **github-action:** update goreleaser/goreleaser-action ( v7.0.0 → v7.2.1 ) ([#50](https://github.com/haraldkoch/tplink-plug-exporter/issues/50)) ([a34c7cc](https://github.com/haraldkoch/tplink-plug-exporter/commit/a34c7ccf7c3eb20537923aee7fa752cc30b0c533))
* **github-action:** Update renovatebot/github-action ( v44.2.6 → v46.0.0 ) ([#13](https://github.com/haraldkoch/tplink-plug-exporter/issues/13)) ([989205c](https://github.com/haraldkoch/tplink-plug-exporter/commit/989205cb16361a3b1a4d155a9896a94bb6f2461f))
* **github-action:** update renovatebot/github-action ( v46.0.2 → v46.1.0 ) ([#20](https://github.com/haraldkoch/tplink-plug-exporter/issues/20)) ([2e71e18](https://github.com/haraldkoch/tplink-plug-exporter/commit/2e71e18ee476c3b64451e0f08f9e08e485b60a28))
* restructure repository with modern layout and workflows ([#75](https://github.com/haraldkoch/tplink-plug-exporter/issues/75)) ([5071b11](https://github.com/haraldkoch/tplink-plug-exporter/commit/5071b1127885c9ed55276c6b0b2ed2f91e94b4b1))
* support powerstrips like HS300 ([dd56d46](https://github.com/haraldkoch/tplink-plug-exporter/commit/dd56d46d8e302eb0145086dbd110b0febaa41286)), closes [#8](https://github.com/haraldkoch/tplink-plug-exporter/issues/8)


### Bug Fixes

* **container:** update alpine ( 3.23.3 → 3.23.4 ) ([#39](https://github.com/haraldkoch/tplink-plug-exporter/issues/39)) ([959f279](https://github.com/haraldkoch/tplink-plug-exporter/commit/959f27977ce9263a9590eec1892ab0fb98d2c865))
* **container:** update image alpine (3.24.0 ➔ 3.24.1) ([#55](https://github.com/haraldkoch/tplink-plug-exporter/issues/55)) ([32f3383](https://github.com/haraldkoch/tplink-plug-exporter/commit/32f33830bb86aefd8d4084b046250ce397861089))
* correctly serving default /metrics path ([79817d0](https://github.com/haraldkoch/tplink-plug-exporter/commit/79817d03e122540f994fafbc190489149ac228b4))
* **deps:** update module github.com/mitchellh/mapstructure to v1.5.0 ([#5](https://github.com/haraldkoch/tplink-plug-exporter/issues/5)) ([ef2cc35](https://github.com/haraldkoch/tplink-plug-exporter/commit/ef2cc350c838ca5a8f20bbfbfe3f70c6650a9d91))
* **deps:** update module github.com/prometheus/client_golang (v1.24.0 ➔ v1.24.1) ([#67](https://github.com/haraldkoch/tplink-plug-exporter/issues/67)) ([5f663d8](https://github.com/haraldkoch/tplink-plug-exporter/commit/5f663d8257b0afdc1575d858bd6bb11e9a97faf1))
* **deps:** update module github.com/prometheus/client_golang to v1.23.2 ([#6](https://github.com/haraldkoch/tplink-plug-exporter/issues/6)) ([3976874](https://github.com/haraldkoch/tplink-plug-exporter/commit/3976874d7bbb5ef3913d355ede8cdfa2e535c829))
* **deps:** update module github.com/sirupsen/logrus to v1.9.4 ([#7](https://github.com/haraldkoch/tplink-plug-exporter/issues/7)) ([1e87064](https://github.com/haraldkoch/tplink-plug-exporter/commit/1e87064666e592fe38bcdd435e98718d30e6bad9))
* **github-action:** update actions/create-github-app-token ( v2.2.1 → v2.2.2 ) ([#28](https://github.com/haraldkoch/tplink-plug-exporter/issues/28)) ([1cf1414](https://github.com/haraldkoch/tplink-plug-exporter/commit/1cf1414a7d6f7bce8bad3c76c1b39590e5cef68b))
* **github-action:** update actions/create-github-app-token ( v3.1.0 → v3.1.1 ) ([#37](https://github.com/haraldkoch/tplink-plug-exporter/issues/37)) ([4d983dd](https://github.com/haraldkoch/tplink-plug-exporter/commit/4d983dd7329439636ce07f1029e9a4a243e0e915))
* **github-action:** update actions/upload-artifact ( v7.0.0 → v7.0.1 ) ([#35](https://github.com/haraldkoch/tplink-plug-exporter/issues/35)) ([ed2c201](https://github.com/haraldkoch/tplink-plug-exporter/commit/ed2c20151bbcf51226600d106a7b91f9d616f85d))
* **github-action:** update renovatebot/github-action ( v44.2.5 → v44.2.6 ) ([#12](https://github.com/haraldkoch/tplink-plug-exporter/issues/12)) ([9221004](https://github.com/haraldkoch/tplink-plug-exporter/commit/922100443af742d3d0f1cf69ad4cc39a6a3ca422))
* **github-action:** update renovatebot/github-action ( v46.0.0 → v46.0.1 ) ([#16](https://github.com/haraldkoch/tplink-plug-exporter/issues/16)) ([f227e7b](https://github.com/haraldkoch/tplink-plug-exporter/commit/f227e7b210579eb5a3be5e912c0580c2e7cc064d))
* **github-action:** update renovatebot/github-action ( v46.0.1 → v46.0.2 ) ([#17](https://github.com/haraldkoch/tplink-plug-exporter/issues/17)) ([a5d83ce](https://github.com/haraldkoch/tplink-plug-exporter/commit/a5d83ce21cbec0912983f7fb7dc1d970d3bd3a31))
* **github-action:** update renovatebot/github-action ( v46.1.0 → v46.1.1 ) ([#21](https://github.com/haraldkoch/tplink-plug-exporter/issues/21)) ([e9304e9](https://github.com/haraldkoch/tplink-plug-exporter/commit/e9304e9564bcdccb664f4afbbceca61aca89bde7))
* **github-action:** update renovatebot/github-action ( v46.1.1 → v46.1.2 ) ([#23](https://github.com/haraldkoch/tplink-plug-exporter/issues/23)) ([f3ea20b](https://github.com/haraldkoch/tplink-plug-exporter/commit/f3ea20beaef49b79d9cfe8481919edca4dc00463))
* **github-action:** update renovatebot/github-action ( v46.1.10 → v46.1.11 ) ([#43](https://github.com/haraldkoch/tplink-plug-exporter/issues/43)) ([690995e](https://github.com/haraldkoch/tplink-plug-exporter/commit/690995e4c57cee7b63995cf9190e8efbab5bc346))
* **github-action:** update renovatebot/github-action ( v46.1.11 → v46.1.12 ) ([#44](https://github.com/haraldkoch/tplink-plug-exporter/issues/44)) ([50eadb9](https://github.com/haraldkoch/tplink-plug-exporter/commit/50eadb930ffedfc25ba9570c97a940414ca25c18))
* **github-action:** update renovatebot/github-action ( v46.1.12 → v46.1.13 ) ([#45](https://github.com/haraldkoch/tplink-plug-exporter/issues/45)) ([4628b14](https://github.com/haraldkoch/tplink-plug-exporter/commit/4628b1485391c4e45b18d01f7690571f0394aa30))
* **github-action:** update renovatebot/github-action ( v46.1.13 → v46.1.14 ) ([#46](https://github.com/haraldkoch/tplink-plug-exporter/issues/46)) ([8370d59](https://github.com/haraldkoch/tplink-plug-exporter/commit/8370d5920d82f432ecdc43585032769617a898d6))
* **github-action:** update renovatebot/github-action ( v46.1.2 → v46.1.3 ) ([#26](https://github.com/haraldkoch/tplink-plug-exporter/issues/26)) ([89bf23c](https://github.com/haraldkoch/tplink-plug-exporter/commit/89bf23c5274c38abc6b4bbb4b8050bb21ee1aeca))
* **github-action:** update renovatebot/github-action ( v46.1.3 → v46.1.4 ) ([#27](https://github.com/haraldkoch/tplink-plug-exporter/issues/27)) ([4711ed5](https://github.com/haraldkoch/tplink-plug-exporter/commit/4711ed546b9423514affad5518da2a99a4d01eb5))
* **github-action:** update renovatebot/github-action ( v46.1.4 → v46.1.5 ) ([#30](https://github.com/haraldkoch/tplink-plug-exporter/issues/30)) ([6dccbec](https://github.com/haraldkoch/tplink-plug-exporter/commit/6dccbec01e9a25cef1d6de0e6a9f55fdcd6df8ec))
* **github-action:** update renovatebot/github-action ( v46.1.5 → v46.1.6 ) ([#31](https://github.com/haraldkoch/tplink-plug-exporter/issues/31)) ([6432e23](https://github.com/haraldkoch/tplink-plug-exporter/commit/6432e236b4693c8ce041beebd3d7701990392c29))
* **github-action:** update renovatebot/github-action ( v46.1.6 → v46.1.7 ) ([#33](https://github.com/haraldkoch/tplink-plug-exporter/issues/33)) ([6dd9dc3](https://github.com/haraldkoch/tplink-plug-exporter/commit/6dd9dc3ddb78f4505e86cc4f441fd6c6087256ee))
* **github-action:** update renovatebot/github-action ( v46.1.7 → v46.1.8 ) ([#34](https://github.com/haraldkoch/tplink-plug-exporter/issues/34)) ([0b06200](https://github.com/haraldkoch/tplink-plug-exporter/commit/0b06200522d718f89d79b4dcf03f36de08eb0faa))
* **github-action:** update renovatebot/github-action ( v46.1.8 → v46.1.9 ) ([#38](https://github.com/haraldkoch/tplink-plug-exporter/issues/38)) ([5685efa](https://github.com/haraldkoch/tplink-plug-exporter/commit/5685efa40d850b11ce49beb2da1daf13b9f47b24))
* **github-action:** update renovatebot/github-action ( v46.1.9 → v46.1.10 ) ([#41](https://github.com/haraldkoch/tplink-plug-exporter/issues/41)) ([eae4c9b](https://github.com/haraldkoch/tplink-plug-exporter/commit/eae4c9b3c950feb1ac1d0ce4546b3b6df512cf30))
* make goreleaser and PR workflows work correctly ([#77](https://github.com/haraldkoch/tplink-plug-exporter/issues/77)) ([007e0f2](https://github.com/haraldkoch/tplink-plug-exporter/commit/007e0f214d8dfa314df382c1478fe3e0225fa286))
* support emeter key with units ([0a31bfc](https://github.com/haraldkoch/tplink-plug-exporter/commit/0a31bfc49a30f5bb4e3d3e5a82b8b4f4744c07f8)), closes [#1](https://github.com/haraldkoch/tplink-plug-exporter/issues/1)


### Continuous Integration

* **github-action:** update action actions/checkout (v6.0.2 ➔ v6.0.3) ([#52](https://github.com/haraldkoch/tplink-plug-exporter/issues/52)) ([e8ac647](https://github.com/haraldkoch/tplink-plug-exporter/commit/e8ac647fa90fcc60cfd85cfc7577d7bdb1a55437))
* **github-action:** Update action actions/checkout (v6.0.3 ➔ v7.0.0) ([#56](https://github.com/haraldkoch/tplink-plug-exporter/issues/56)) ([28bbcca](https://github.com/haraldkoch/tplink-plug-exporter/commit/28bbccaee74b7114ad331a3792508dab91e70c5c))
* **github-action:** update action actions/checkout (v7.0.0 ➔ v7.0.1) ([#65](https://github.com/haraldkoch/tplink-plug-exporter/issues/65)) ([36bf6ad](https://github.com/haraldkoch/tplink-plug-exporter/commit/36bf6ad8dbfcbfb760cb68bb1eac192a634e185b))
* **github-action:** update action actions/setup-go (v6.4.0 ➔ v6.5.0) ([#58](https://github.com/haraldkoch/tplink-plug-exporter/issues/58)) ([5116190](https://github.com/haraldkoch/tplink-plug-exporter/commit/51161904edcf4adaf5ee38369408cef78b5a74c2))
* **github-action:** Update action actions/setup-go (v6.5.0 ➔ v7.0.0) ([#63](https://github.com/haraldkoch/tplink-plug-exporter/issues/63)) ([7ed6094](https://github.com/haraldkoch/tplink-plug-exporter/commit/7ed6094b504f9daceb9b63f6264f2638d05178bd))
* **github-action:** update action goreleaser/goreleaser-action (v7.2.1 ➔ v7.2.2) ([#51](https://github.com/haraldkoch/tplink-plug-exporter/issues/51)) ([11be28c](https://github.com/haraldkoch/tplink-plug-exporter/commit/11be28cfb5747f1bd794a43d8028a0b089aeb5bf))
* **github-action:** update action goreleaser/goreleaser-action (v7.2.2 ➔ v7.2.3) ([#60](https://github.com/haraldkoch/tplink-plug-exporter/issues/60)) ([8c16f78](https://github.com/haraldkoch/tplink-plug-exporter/commit/8c16f78dd65e50fb7b145e4802057d8e022a57a6))
* **github-action:** update action renovatebot/github-action (v46.1.14 ➔ v46.1.15) ([#53](https://github.com/haraldkoch/tplink-plug-exporter/issues/53)) ([c4c62e9](https://github.com/haraldkoch/tplink-plug-exporter/commit/c4c62e99bad8a6d2c3537c11954772a2cb0fee80))
* **github-action:** update action renovatebot/github-action (v46.1.15 ➔ v46.1.16) ([#57](https://github.com/haraldkoch/tplink-plug-exporter/issues/57)) ([da61ec9](https://github.com/haraldkoch/tplink-plug-exporter/commit/da61ec9b198cb84fbed50d756a912f1dc5138222))
* **github-action:** update action renovatebot/github-action (v46.1.16 ➔ v46.1.17) ([#59](https://github.com/haraldkoch/tplink-plug-exporter/issues/59)) ([611e32b](https://github.com/haraldkoch/tplink-plug-exporter/commit/611e32b5b7c9b5644355ff61a66f87f14d408c09))
* **github-action:** update action renovatebot/github-action (v46.1.17 ➔ v46.1.18) ([#61](https://github.com/haraldkoch/tplink-plug-exporter/issues/61)) ([645d3c6](https://github.com/haraldkoch/tplink-plug-exporter/commit/645d3c6c1d2b6b2e23f3de6b4b6c6355ae77c0ec))
* **github-action:** update action renovatebot/github-action (v46.1.18 ➔ v46.1.19) ([#62](https://github.com/haraldkoch/tplink-plug-exporter/issues/62)) ([6e2d355](https://github.com/haraldkoch/tplink-plug-exporter/commit/6e2d35598b58919e0f59077cd493c76ed1cdbf16))
* **github-action:** update action renovatebot/github-action (v46.1.19 ➔ v46.1.20) ([#64](https://github.com/haraldkoch/tplink-plug-exporter/issues/64)) ([58bc5e1](https://github.com/haraldkoch/tplink-plug-exporter/commit/58bc5e1d6cf942d2cb89915997ce9a25a07b5bc1))
* **github-action:** update action renovatebot/github-action (v46.1.20 ➔ v46.1.21) ([#68](https://github.com/haraldkoch/tplink-plug-exporter/issues/68)) ([b799121](https://github.com/haraldkoch/tplink-plug-exporter/commit/b7991218a1ad10abe20005540a6bb5d8cd1b19eb))
* **github-action:** update action renovatebot/github-action (v46.1.21 ➔ v46.2.0) ([#69](https://github.com/haraldkoch/tplink-plug-exporter/issues/69)) ([89e30cc](https://github.com/haraldkoch/tplink-plug-exporter/commit/89e30cc3ae8895f87d88a64cc6ed7b91f8c0b841))
* **github-action:** update action renovatebot/github-action (v46.2.0 ➔ v46.2.1) ([#70](https://github.com/haraldkoch/tplink-plug-exporter/issues/70)) ([6336f8c](https://github.com/haraldkoch/tplink-plug-exporter/commit/6336f8c113edd0fff2a133ca822d021842d4869a))
* **github-action:** update action renovatebot/github-action (v46.2.1 ➔ v46.2.2) ([#72](https://github.com/haraldkoch/tplink-plug-exporter/issues/72)) ([c00ed07](https://github.com/haraldkoch/tplink-plug-exporter/commit/c00ed07904d658995777275c45c09e8b444480ee))


### Miscellaneous Chores

* add Dockerfile ([#4](https://github.com/haraldkoch/tplink-plug-exporter/issues/4)) ([66bf73f](https://github.com/haraldkoch/tplink-plug-exporter/commit/66bf73f89719bba085008ccddeaa0447eba34d8e))
* add github actions to build go binary ([ce1825d](https://github.com/haraldkoch/tplink-plug-exporter/commit/ce1825d66e110db8a343d9832b1ad2abaf50c98b))
* add license ([#7](https://github.com/haraldkoch/tplink-plug-exporter/issues/7)) ([cc4a731](https://github.com/haraldkoch/tplink-plug-exporter/commit/cc4a731ac8cd148f6fea4fec5f5844d032814cf5)), closes [#6](https://github.com/haraldkoch/tplink-plug-exporter/issues/6)
* add local renovate action ([cba15bb](https://github.com/haraldkoch/tplink-plug-exporter/commit/cba15bb9c41c136d178c1643c1f0b72afaefd400))
* add success ([334b6fe](https://github.com/haraldkoch/tplink-plug-exporter/commit/334b6fe6825eccb3b7c870cebfab73c669c9c6fe))
* **deps:** add renovate.json ([#1](https://github.com/haraldkoch/tplink-plug-exporter/issues/1)) ([293fa71](https://github.com/haraldkoch/tplink-plug-exporter/commit/293fa7182bd4595b327e3eacf34b38b16273000d))
* **deps:** pin goreleaser/goreleaser-action action to e435ccd ([#14](https://github.com/haraldkoch/tplink-plug-exporter/issues/14)) ([468cd23](https://github.com/haraldkoch/tplink-plug-exporter/commit/468cd2335d8341927b32054712724d972c5f7825))
* **deps:** pin goreleaser/goreleaser-action action to e435ccd ([#2](https://github.com/haraldkoch/tplink-plug-exporter/issues/2)) ([80c0bfd](https://github.com/haraldkoch/tplink-plug-exporter/commit/80c0bfd93ee724b86db08cfe3b064e5a103be18d))
* **deps:** update actions/setup-go digest to 4a36011 ([#32](https://github.com/haraldkoch/tplink-plug-exporter/issues/32)) ([450b19d](https://github.com/haraldkoch/tplink-plug-exporter/commit/450b19dffec62a2332eccd8d717ec88eca92e4b4))
* **deps:** update actions/setup-go digest to 4b73464 ([#24](https://github.com/haraldkoch/tplink-plug-exporter/issues/24)) ([009a022](https://github.com/haraldkoch/tplink-plug-exporter/commit/009a0225e48e39a250660e735e3648846d225f54))
* **deps:** update goreleaser/goreleaser-action digest to 1a80836 ([#42](https://github.com/haraldkoch/tplink-plug-exporter/issues/42)) ([35118b1](https://github.com/haraldkoch/tplink-plug-exporter/commit/35118b1a6dc59451b8629f3198cc94bc01633cdd))
* **deps:** update goreleaser/goreleaser-action digest to 5daf1e9 ([#48](https://github.com/haraldkoch/tplink-plug-exporter/issues/48)) ([f271db8](https://github.com/haraldkoch/tplink-plug-exporter/commit/f271db8c25ae8c078df813f605692eab0c8d55d7))
* **deps:** update goreleaser/goreleaser-action digest to e24998b ([#40](https://github.com/haraldkoch/tplink-plug-exporter/issues/40)) ([a22c8d2](https://github.com/haraldkoch/tplink-plug-exporter/commit/a22c8d28c512faa94b365cdbd319a529abb657ce))
* enable dockerfile to produce arm64 image ([#10](https://github.com/haraldkoch/tplink-plug-exporter/issues/10)) ([9199b34](https://github.com/haraldkoch/tplink-plug-exporter/commit/9199b34f2475c10a6638d014c34e02a7178c8e1f))
* go v1.26.6 ([#78](https://github.com/haraldkoch/tplink-plug-exporter/issues/78)) ([1e42e50](https://github.com/haraldkoch/tplink-plug-exporter/commit/1e42e50a7f997de0609096350e0e455081c8c1e1))
* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.6.0 ➔ v1.7.0) ([#79](https://github.com/haraldkoch/tplink-plug-exporter/issues/79)) ([5278081](https://github.com/haraldkoch/tplink-plug-exporter/commit/52780815be38afcd0bcea4a856cc2ed47c9561b4))
* **mise:** update tool syft (1.50.0 ➔ 1.51.0) ([#80](https://github.com/haraldkoch/tplink-plug-exporter/issues/80)) ([3a14251](https://github.com/haraldkoch/tplink-plug-exporter/commit/3a142513fb82af38962da92061921a768a0185f4))
* rename ([2a022fb](https://github.com/haraldkoch/tplink-plug-exporter/commit/2a022fb1fc9636c21228259fb0e41def0c0b4889))
* rename renovate file again ([86d7dcb](https://github.com/haraldkoch/tplink-plug-exporter/commit/86d7dcb333cda7d7b7227740540b7a6dbd241962))
* rename workflows ([b8fdf7e](https://github.com/haraldkoch/tplink-plug-exporter/commit/b8fdf7e5ba07c389dedfb01990047ccdf096f729))
* replace goreleaser config ([91ee734](https://github.com/haraldkoch/tplink-plug-exporter/commit/91ee73497ff93daf135a5204bdd9312b5ec7549a))
* run goreleaser as bot ([aded79a](https://github.com/haraldkoch/tplink-plug-exporter/commit/aded79aedc2382490d048610296d64ff42d04459))
* separate pull/release workflows ([ee2eee1](https://github.com/haraldkoch/tplink-plug-exporter/commit/ee2eee18da5eef6722fd3c01b67c49938a4fd145))
* try renovate.json ([39eaf5f](https://github.com/haraldkoch/tplink-plug-exporter/commit/39eaf5fa162ea3a0421431fa1c445ce9f17e554d))
* update goreleaser workflow ([88821b4](https://github.com/haraldkoch/tplink-plug-exporter/commit/88821b4e5e4180faa5d4831ec4d02001ac60ddeb))
* update prometheus dependencies, import logrus directly ([#14](https://github.com/haraldkoch/tplink-plug-exporter/issues/14)) ([eb68b73](https://github.com/haraldkoch/tplink-plug-exporter/commit/eb68b731781ed3e0d17f93ab634f6a284136d3cc))
* update reonvate config; add go postUpdateOptions ([#74](https://github.com/haraldkoch/tplink-plug-exporter/issues/74)) ([ebd5292](https://github.com/haraldkoch/tplink-plug-exporter/commit/ebd5292782599b6bdb0da96b3e52ee148dca8e0c))
