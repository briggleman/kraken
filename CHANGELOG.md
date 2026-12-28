# Changelog

## [0.72.0](https://github.com/briggleman/kraken/compare/v0.71.3...v0.72.0) (2026-12-28)


### Features

* **share:** add a platform mark to share pages and cards, and document the share surfaces ([#498](https://github.com/briggleman/kraken/issues/498)) ([30d8c84](https://github.com/briggleman/kraken/commit/30d8c8408a0b5603da763455cefbf71e394a5d76))
* **specs:** require a Windrose invite code so share links can show it ([#497](https://github.com/briggleman/kraken/issues/497)) ([aec3b6e](https://github.com/briggleman/kraken/commit/aec3b6e7c5d2a4937c65e51c01487c688520f51b))


### Bug Fixes

* **web:** stop the drill-in side column scrolling sideways at mid widths ([#501](https://github.com/briggleman/kraken/issues/501)) ([0f1a4d0](https://github.com/briggleman/kraken/commit/0f1a4d0bb69337bae310ffc6674c4980fad08270))

## [0.71.3](https://github.com/briggleman/kraken/compare/v0.71.2...v0.71.3) (2026-12-18)


### Bug Fixes

* **agent:** stop the crash watchdog reporting a dead server as running ([#493](https://github.com/briggleman/kraken/issues/493)) ([07ac21d](https://github.com/briggleman/kraken/commit/07ac21d3ab08c05773570c18cce8dbd87fc15d36))

## [0.71.2](https://github.com/briggleman/kraken/compare/v0.71.1...v0.71.2) (2026-12-17)


### Bug Fixes

* **deps:** patch go 1.26.12 and pkg/sftp, refresh dependencies ([#487](https://github.com/briggleman/kraken/issues/487)) ([3deaeb9](https://github.com/briggleman/kraken/commit/3deaeb9a7db093e1b49ef710a6718bfe89053257))

## [0.71.1](https://github.com/briggleman/kraken/compare/v0.71.0...v0.71.1) (2026-11-19)


### Bug Fixes

* **panel:** serialise share card drawing and patch go 1.26.11 ([#485](https://github.com/briggleman/kraken/issues/485)) ([e11373b](https://github.com/briggleman/kraken/commit/e11373b09b02403dc95d4733d9a1ef7393fe7a36))

## [0.71.0](https://github.com/briggleman/kraken/compare/v0.70.0...v0.71.0) (2026-11-19)


### Features

* **api:** mint, list and revoke server share links ([#477](https://github.com/briggleman/kraken/issues/477)) ([b094f9d](https://github.com/briggleman/kraken/commit/b094f9d3d9e8bd7a58e0e6da37f4b166b45e10fe))
* **panel:** draw the share card image in Go ([#479](https://github.com/briggleman/kraken/issues/479)) ([e2556a9](https://github.com/briggleman/kraken/commit/e2556a982fdb0cbd01654836de00679c84675f5c))
* **panel:** serve the public page a server share link opens ([#478](https://github.com/briggleman/kraken/issues/478)) ([c4d6485](https://github.com/briggleman/kraken/commit/c4d6485d320824cfe12b94d533c3c9fa638b63bf))
* **specs:** declare how players join a server ([#476](https://github.com/briggleman/kraken/issues/476)) ([1b61fc2](https://github.com/briggleman/kraken/commit/1b61fc213e8aa763538be39e57e85e7497a53d2d))
* **web:** create, list and revoke share links from the drill-in ([#480](https://github.com/briggleman/kraken/issues/480)) ([1cf0548](https://github.com/briggleman/kraken/commit/1cf0548dc8e4c0109dbd86b1cd68120d442856b6))

## [0.70.0](https://github.com/briggleman/kraken/compare/v0.69.1...v0.70.0) (2026-11-18)


### Features

* **specs:** show who is online on windrose servers ([#474](https://github.com/briggleman/kraken/issues/474)) ([5d6e9dc](https://github.com/briggleman/kraken/commit/5d6e9dccc0abea2852ff3eb3610f0ca3e70ccd5d))


### Bug Fixes

* **specs:** let windrose sign in from a windows container ([#471](https://github.com/briggleman/kraken/issues/471)) ([c9dfbfb](https://github.com/briggleman/kraken/commit/c9dfbfb895e10830e38cf750ff91a6594f0c6fb4))

## [0.69.1](https://github.com/briggleman/kraken/compare/v0.69.0...v0.69.1) (2026-11-13)


### Bug Fixes

* **agent:** retry the transparent network once docker is up ([#467](https://github.com/briggleman/kraken/issues/467)) ([b0e19cf](https://github.com/briggleman/kraken/commit/b0e19cf9adff1b0066eb5921bb36915eb67c2894))

## [0.69.0](https://github.com/briggleman/kraken/compare/v0.68.0...v0.69.0) (2026-10-22)


### Features

* **specs:** windrose settings tab, world difficulty and save backups ([#462](https://github.com/briggleman/kraken/issues/462)) ([12919cc](https://github.com/briggleman/kraken/commit/12919cced6e2bb5b920c033b0ff464aa2b51a973))


### Performance Improvements

* **web:** apply console lines once per frame, and stop re-allocating the sparkline canvas ([#464](https://github.com/briggleman/kraken/issues/464)) ([f2e476b](https://github.com/briggleman/kraken/commit/f2e476b7e0147e49ee91d5b6e490c6bb1096e7e8))

## [0.68.0](https://github.com/briggleman/kraken/compare/v0.67.0...v0.68.0) (2026-10-21)


### Features

* **panel:** share a server with other users ([#457](https://github.com/briggleman/kraken/issues/457)) ([0907a22](https://github.com/briggleman/kraken/commit/0907a2218bd70327dad823d3cffe7a9e37d0e8b8))
* **web:** share a server from its drill-in ([#459](https://github.com/briggleman/kraken/issues/459)) ([7896d91](https://github.com/briggleman/kraken/commit/7896d9131c49c1435e66ae5cf90873cf2e65981c))

## [0.67.0](https://github.com/briggleman/kraken/compare/v0.66.0...v0.67.0) (2026-10-17)


### Features

* **panel:** account invites — one-time set-password links by email ([#453](https://github.com/briggleman/kraken/issues/453)) ([f48e1fe](https://github.com/briggleman/kraken/commit/f48e1fe4e4ece50afc45460535ae35472dff547d))
* **panel:** outbound email — smtp settings, mailer, test send, public url ([#452](https://github.com/briggleman/kraken/issues/452)) ([8e49b43](https://github.com/briggleman/kraken/commit/8e49b436b1b7b74203626c6d53fcd6fa5f79526e))
* **web:** send invites from the users sheet, and the set-password sheet they open ([#454](https://github.com/briggleman/kraken/issues/454)) ([88ebd63](https://github.com/briggleman/kraken/commit/88ebd633e21b0db2d9f58f6ed549048af2a6234a))

## [0.66.0](https://github.com/briggleman/kraken/compare/v0.65.2...v0.66.0) (2026-10-17)


### Features

* **panel:** serve apple-app-site-association for ios password autofill ([#447](https://github.com/briggleman/kraken/issues/447)) ([54d7585](https://github.com/briggleman/kraken/commit/54d7585c291da524aba5d2bb0336e56d43d14fff))

## [0.65.2](https://github.com/briggleman/kraken/compare/v0.65.1...v0.65.2) (2026-10-15)


### Bug Fixes

* **agent:** keep steamcmd's depot cache between install passes ([#443](https://github.com/briggleman/kraken/issues/443)) ([636b6d4](https://github.com/briggleman/kraken/commit/636b6d4240455386d78548a648fbbd6e23b3618b))
* **agent:** show steamcmd's content log when an install pass fails ([#442](https://github.com/briggleman/kraken/issues/442)) ([e46a610](https://github.com/briggleman/kraken/commit/e46a6106862d3b18f24306d6d1e5dc3dcfde566d))
* **images:** add dinput8.dll to the steam-win image ([#440](https://github.com/briggleman/kraken/issues/440)) ([d3f5993](https://github.com/briggleman/kraken/commit/d3f599312fc7af76cfef29f50f5681887f1dd413))
* **images:** add inputhost and resourcepolicyclient to the steam-win image ([#444](https://github.com/briggleman/kraken/issues/444)) ([44ae1ba](https://github.com/briggleman/kraken/commit/44ae1ba88ae54a032f3e52b8f1609a1486aa1dc6))

## [0.65.1](https://github.com/briggleman/kraken/compare/v0.65.0...v0.65.1) (2026-10-14)


### Bug Fixes

* **panel:** a published hostname and srv record stick across a refresh ([#439](https://github.com/briggleman/kraken/issues/439)) ([d13d18a](https://github.com/briggleman/kraken/commit/d13d18a8f74a6422723e96bfe8f47fcdd59aecd6))
* **panel:** recreate a port forward whose rule is gone, and let integration errors reach the ui ([#437](https://github.com/briggleman/kraken/issues/437)) ([9132b4a](https://github.com/briggleman/kraken/commit/9132b4af152195583e44134e8a59a0f511953004))

## [0.65.0](https://github.com/briggleman/kraken/compare/v0.64.3...v0.65.0) (2026-10-14)


### Features

* transparent networking for windows game servers ([#435](https://github.com/briggleman/kraken/issues/435)) ([81eea61](https://github.com/briggleman/kraken/commit/81eea61e75c1ffc5bd89bd1bb8d7bef00471e4ef))

## [0.64.3](https://github.com/briggleman/kraken/compare/v0.64.2...v0.64.3) (2026-10-14)


### Bug Fixes

* **agent:** count a NIC bound to a Hyper-V switch in the node network meter ([#433](https://github.com/briggleman/kraken/issues/433)) ([d74027c](https://github.com/briggleman/kraken/commit/d74027cc31d71176262551560a091b9cea697b06))

## [0.64.2](https://github.com/briggleman/kraken/compare/v0.64.1...v0.64.2) (2026-10-12)


### Bug Fixes

* **agent:** share the data dir without setgid, which the systemd unit refuses ([#429](https://github.com/briggleman/kraken/issues/429)) ([1421e2c](https://github.com/briggleman/kraken/commit/1421e2c0c9f0fdfd3c344ccbdd5c2bf1dbc51308))

## [0.64.1](https://github.com/briggleman/kraken/compare/v0.64.0...v0.64.1) (2026-10-12)


### Bug Fixes

* **agent:** share each server's data dir with linux game containers ([#427](https://github.com/briggleman/kraken/issues/427)) ([4904046](https://github.com/briggleman/kraken/commit/49040469784604e9d5b902ae4bed452336ea401e))

## [0.64.0](https://github.com/briggleman/kraken/compare/v0.63.0...v0.64.0) (2026-10-12)


### Features

* grouped, preset-locked game settings and a settings-groups editor in the spec form ([#423](https://github.com/briggleman/kraken/issues/423)) ([50028a8](https://github.com/briggleman/kraken/commit/50028a8f42b042ede1db74c40de38d150e2f30dc))

## [0.63.0](https://github.com/briggleman/kraken/compare/v0.62.0...v0.63.0) (2026-10-09)


### Features

* **agent:** report watchdog restarts in server status ([#415](https://github.com/briggleman/kraken/issues/415)) ([5c8b353](https://github.com/briggleman/kraken/commit/5c8b35303eee413190bae4ebe8b731bb4ea23a84))
* **panel:** register devices for push alerts ([#418](https://github.com/briggleman/kraken/issues/418)) ([137c847](https://github.com/briggleman/kraken/commit/137c847463e6cd694380b16f9637f155d07937dc))
* **panel:** seal push alerts to the device and send them through the relay ([#416](https://github.com/briggleman/kraken/issues/416)) ([f2513aa](https://github.com/briggleman/kraken/commit/f2513aac7fda8eaa961dad0ea871f1306d574d23))
* **panel:** turn fleet events into push alerts ([#419](https://github.com/briggleman/kraken/issues/419)) ([a093c56](https://github.com/briggleman/kraken/commit/a093c56c5d5b32aff163d5f9fdef996f373090e6))


### Bug Fixes

* **panel:** drop held player joins when the server stops, and stamp device marks in utc ([#420](https://github.com/briggleman/kraken/issues/420)) ([bd76143](https://github.com/briggleman/kraken/commit/bd7614338aec3c062b3a80b1d16bcb2076e0ae30))

## [0.62.0](https://github.com/briggleman/kraken/compare/v0.61.0...v0.62.0) (2026-10-09)


### Features

* **specs:** drop validate from the update-on-start pass with a {{VALIDATE}} placeholder ([#408](https://github.com/briggleman/kraken/issues/408)) ([5d22c87](https://github.com/briggleman/kraken/commit/5d22c8763420babbea8bd3f2575253b9e982f922))
* **web:** show the steam build check — build line, card, node band and fleet count ([#410](https://github.com/briggleman/kraken/issues/410)) ([4459ec2](https://github.com/briggleman/kraken/commit/4459ec262c598424ace719003baf0bbe20884935))


### Bug Fixes

* **web:** the start control waits, dimmed and labelled, while an install, update or restore runs ([#404](https://github.com/briggleman/kraken/issues/404)) ([abdf13a](https://github.com/briggleman/kraken/commit/abdf13a3a46fc299296b45dd2f4e3e2e91b9600b))
* **web:** the waiting start control takes the violet, not a dimmed sand ([#406](https://github.com/briggleman/kraken/issues/406)) ([526385a](https://github.com/briggleman/kraken/commit/526385abb17f40d1870edd65804117c88f7c96eb))

## [0.61.0](https://github.com/briggleman/kraken/compare/v0.60.0...v0.61.0) (2026-10-08)


### Features

* **agent:** answer GetAppBuilds from one steamcmd session ([#399](https://github.com/briggleman/kraken/issues/399)) ([924829f](https://github.com/briggleman/kraken/commit/924829f16791c5cb7f7302fd25fcfcdee9a76b87))
* **agent:** scaffold the GetAppBuilds rpc for the steam build check ([#398](https://github.com/briggleman/kraken/issues/398)) ([394b63c](https://github.com/briggleman/kraken/commit/394b63c04c650257f57b20a379e9df8a7584dc34))
* **panel:** skip the update pass on a start when the installed steam build is current ([#401](https://github.com/briggleman/kraken/issues/401)) ([d2eca41](https://github.com/briggleman/kraken/commit/d2eca419aedbb76897d391bc8a42725f348ac67e))
* **panel:** steam build check — daily, on demand, and recorded per server ([#400](https://github.com/briggleman/kraken/issues/400)) ([b080545](https://github.com/briggleman/kraken/commit/b0805454a4503fe327b5d667a457727dc575dca1))


### Bug Fixes

* **agent:** report a steam build check that never reached steam as unavailable ([#402](https://github.com/briggleman/kraken/issues/402)) ([1050f37](https://github.com/briggleman/kraken/commit/1050f377d89d45f7d790cbb75e1f85796b6515a5))
* **console:** keep the step lines when a chatty installer overruns the install log ([#395](https://github.com/briggleman/kraken/issues/395)) ([6cff732](https://github.com/briggleman/kraken/commit/6cff732f54074096d5ab200d74209cdd40365b68))
* **console:** strip ANSI escape sequences from installer and console lines ([#397](https://github.com/briggleman/kraken/issues/397)) ([39102be](https://github.com/briggleman/kraken/commit/39102be3f00bba69d463d1880b3854bfb2a81aab))

## [0.60.0](https://github.com/briggleman/kraken/compare/v0.59.0...v0.60.0) (2026-10-08)


### Features

* **console:** step lines with durations on a system stream, set apart from installer output ([#393](https://github.com/briggleman/kraken/issues/393)) ([699e566](https://github.com/briggleman/kraken/commit/699e56646b88ef5d3c7c8098ca04ef3981ca9507))

## [0.59.0](https://github.com/briggleman/kraken/compare/v0.58.0...v0.59.0) (2026-09-25)


### Features

* **web:** node band instruments as a rail, the stopped count designed, and a shorter retire note — the mock round ported ([#391](https://github.com/briggleman/kraken/issues/391)) ([84712c3](https://github.com/briggleman/kraken/commit/84712c3f8d99f3b67f43a52bd7576beaba7211ab))
* **specs:** palworld runs windows-native on a windows node ([#390](https://github.com/briggleman/kraken/issues/390)) ([25901b2](https://github.com/briggleman/kraken/commit/25901b2a308d73264a744bb4b8991e434a7e95cb))
* the agent reports every managed container with its state, so the panel can say when a server has none ([#389](https://github.com/briggleman/kraken/issues/389)) ([f833995](https://github.com/briggleman/kraken/commit/f8339956b37a9c2649192bf511db4b2d6d61d2f7))


### Bug Fixes

* keep the previous install log across a reinstall and say when an offline server has no container ([#384](https://github.com/briggleman/kraken/issues/384)) ([b044aba](https://github.com/briggleman/kraken/commit/b044aba80f76629ff5e9ff6c3d0b27048c5a4aeb))
* **panel:** retire probe keeps node edits, revive re-enables schedules after a failed install, stop-refusal hints at final_backup false ([#382](https://github.com/briggleman/kraken/issues/382)) ([406514c](https://github.com/briggleman/kraken/commit/406514c1c45c2969dea77eecbd9d71f47ca4d779))
* **panel:** rotate the install log before the state write, and keep an older good read when a newer one fails ([#388](https://github.com/briggleman/kraken/issues/388)) ([7c1d6b2](https://github.com/briggleman/kraken/commit/7c1d6b29a8addb3a5848e2e056af281f0a560c39))
* **web:** retired-group note generation, in-flight reset and read timeout, revive help text ([#383](https://github.com/briggleman/kraken/issues/383)) ([1b26437](https://github.com/briggleman/kraken/commit/1b26437a29888cc83f3480451b3440218d8a1d36))

## [0.58.0](https://github.com/briggleman/kraken/compare/v0.57.0...v0.58.0) (2026-09-24)


### Features

* **web:** retire, revive and the restore meter — the mock round ported ([#378](https://github.com/briggleman/kraken/issues/378)) ([d09885e](https://github.com/briggleman/kraken/commit/d09885e650c126c7071c7a4b3b2646053d0b6dde))

## [0.57.0](https://github.com/briggleman/kraken/compare/v0.56.0...v0.57.0) (2026-09-24)


### ⚠ BREAKING CHANGES

* `DELETE /servers/{id}` now deletes only a retired server permanently, answering 200 with `{note, removal_pending}`; on any other server it answers 409 `server_not_retired`. Retire a live server first with `POST /servers/{id}/retire`, which is what the UI's button now does.

### Features

* retire a server instead of deleting it, and revive it later with a backup restored ([#376](https://github.com/briggleman/kraken/issues/376)) ([695baed](https://github.com/briggleman/kraken/commit/695baeda77ceeeabd4e0e4731480dfdf277e8692))


### Bug Fixes

* a blank required setting yields to a default the spec gains later ([#374](https://github.com/briggleman/kraken/issues/374)) ([24424a8](https://github.com/briggleman/kraken/commit/24424a81f12e50c12a32a579425752fe70c218cf))
* **panel:** the node-scoped power route refuses a server that is not on that node ([#373](https://github.com/briggleman/kraken/issues/373)) ([cc1daa7](https://github.com/briggleman/kraken/commit/cc1daa7b41b0dac40cef0a59282ccb9221e4fb15))
* **web:** the drill-in's detail refresh no longer puts an older server state back ([#372](https://github.com/briggleman/kraken/issues/372)) ([1504475](https://github.com/briggleman/kraken/commit/1504475e910510858484bfd25ad8fe936e480e61))

## [0.56.0](https://github.com/briggleman/kraken/compare/v0.55.0...v0.56.0) (2026-09-24)


### Features

* backup restore streams progress and holds the server in a restoring state ([#366](https://github.com/briggleman/kraken/issues/366)) ([a84cd41](https://github.com/briggleman/kraken/commit/a84cd41b5941e99dddd0e9c3ef038c0c0c13afc1))


### Bug Fixes

* a delete that cannot reach the node is remembered and finished later ([#370](https://github.com/briggleman/kraken/issues/370)) ([f0963cf](https://github.com/briggleman/kraken/commit/f0963cfda8e50b55de90e0d7ce3d32ec5e412f6b))
* **agent:** never run the install pass while a container holds the data dir ([#362](https://github.com/briggleman/kraken/issues/362)) ([192b20e](https://github.com/briggleman/kraken/commit/192b20e3b1786fa687e7bba3a04652a3805ece29))
* **agent:** recover from a failed steamcmd commit and decode the state bits ([#364](https://github.com/briggleman/kraken/issues/364)) ([d5d5464](https://github.com/briggleman/kraken/commit/d5d54646738a278ae0fec0ff99629e38e7cff24d))
* **panel:** agent operation failures answer with the cause instead of a 502 ([#365](https://github.com/briggleman/kraken/issues/365)) ([a23675e](https://github.com/briggleman/kraken/commit/a23675e65b72fade084db695977286f2ff811d0f))
* **panel:** the required-settings gate covers scheduled and node-scoped restarts ([#363](https://github.com/briggleman/kraken/issues/363)) ([89cc749](https://github.com/briggleman/kraken/commit/89cc74916c4b5a25dda9eb314b939c50b97709ed))

## [0.55.0](https://github.com/briggleman/kraken/compare/v0.54.0...v0.55.0) (2026-09-23)


### Features

* required game settings, and a start gate that enforces them ([#357](https://github.com/briggleman/kraken/issues/357)) ([b059d82](https://github.com/briggleman/kraken/commit/b059d82746dd86825cd4b997b24fd2c8394e1f1c))


### Bug Fixes

* **agent:** wait for a removed container's name before recreating it ([#355](https://github.com/briggleman/kraken/issues/355)) ([0c07f38](https://github.com/briggleman/kraken/commit/0c07f3859a56793fa89eb29126ddc3f7e8303d34))
* **panel:** skip the update pass on the first start after an install ([#356](https://github.com/briggleman/kraken/issues/356)) ([1d1a2f5](https://github.com/briggleman/kraken/commit/1d1a2f5619dfbe078e20d4b2c2092fd4b0f2c929))

## [0.54.0](https://github.com/briggleman/kraken/compare/v0.53.0...v0.54.0) (2026-09-17)


### Features

* **panel:** the untracked-container badge names the containers it counts ([#344](https://github.com/briggleman/kraken/issues/344)) ([7bb789c](https://github.com/briggleman/kraken/commit/7bb789c03c38760e4af6c80e5af3c97d65ad1c4b))

## [0.53.0](https://github.com/briggleman/kraken/compare/v0.52.0...v0.53.0) (2026-09-17)


### Features

* **panel:** login rate limiting that works when the client ip is unrecoverable ([#341](https://github.com/briggleman/kraken/issues/341)) ([50f3bcf](https://github.com/briggleman/kraken/commit/50f3bcfeb361b9d2ac3817f1502f21a526acf534))


### Bug Fixes

* **api:** schedule action enum and validation include replicate ([#336](https://github.com/briggleman/kraken/issues/336)) ([a5362bf](https://github.com/briggleman/kraken/commit/a5362bfd4a9a7b3ad3b1a0c2a7854d90399f0609))
* **panel:** a failed pre-update stop keeps the server's state instead of landing in install_failed ([#339](https://github.com/briggleman/kraken/issues/339)) ([d1dfe3f](https://github.com/briggleman/kraken/commit/d1dfe3f031bcdc4fd765544c7a2741d764b8d5c4))
* **panel:** prune the audit log to a configurable retention window ([#338](https://github.com/briggleman/kraken/issues/338)) ([3b7ce18](https://github.com/briggleman/kraken/commit/3b7ce18495e36bfd18e65ffe0ef9ff574dbdb784))

## [0.52.0](https://github.com/briggleman/kraken/compare/v0.51.0...v0.52.0) (2026-09-16)


### Features

* **panel:** harden download tokens with content-length, session binding, one auth chain, and rate limits ([#325](https://github.com/briggleman/kraken/issues/325)) ([412ae92](https://github.com/briggleman/kraken/commit/412ae928ff0385777a805bbaf70101b228e9d9eb))

## [0.51.0](https://github.com/briggleman/kraken/compare/v0.50.2...v0.51.0) (2026-09-15)


### Features

* **panel:** stream file downloads through a short-lived token ([#323](https://github.com/briggleman/kraken/issues/323)) ([776ae66](https://github.com/briggleman/kraken/commit/776ae66c7a9d3fddd0b3bcaa0b30fdf7ad5ac194))


### Bug Fixes

* **web:** console key, stale clock on hidden start, and shared error formatting ([#321](https://github.com/briggleman/kraken/issues/321)) ([d5e99b9](https://github.com/briggleman/kraken/commit/d5e99b9bcceaea30db17b0726b496f0332e71df6))

## [0.50.2](https://github.com/briggleman/kraken/compare/v0.50.1...v0.50.2) (2026-09-15)


### Bug Fixes

* **web:** keep fleet state fresh when one poll request fails and show when it is stale ([#317](https://github.com/briggleman/kraken/issues/317)) ([776c008](https://github.com/briggleman/kraken/commit/776c008021bf33302bdd93f15613574dde4767ac))
* **web:** re-pin the console when switching to the install log and allow it while installing ([#318](https://github.com/briggleman/kraken/issues/318)) ([228ba81](https://github.com/briggleman/kraken/commit/228ba819233b5fe284cf64048d8dd1febfbe0b42))

## [0.50.1](https://github.com/briggleman/kraken/compare/v0.50.0...v0.50.1) (2026-09-15)


### Bug Fixes

* **agent:** treat steamcmd "state is 0x6 after update job" as an install failure ([#310](https://github.com/briggleman/kraken/issues/310)) ([53871d4](https://github.com/briggleman/kraken/commit/53871d4c5e6c4ae6312523635c09447b21d6699c))
* **web:** clear the updating label and power controls when the server leaves installing ([#312](https://github.com/briggleman/kraken/issues/312)) ([07cb7d1](https://github.com/briggleman/kraken/commit/07cb7d1fd18ac70e2a1d05d40892eac04c6231bb))
* **web:** collapse every backup row by default ([#316](https://github.com/briggleman/kraken/issues/316)) ([794e683](https://github.com/briggleman/kraken/commit/794e683bd6567fa98788a7efca356169a2891f58))

## [0.50.0](https://github.com/briggleman/kraken/compare/v0.49.0...v0.50.0) (2026-09-15)


### Features

* re-run the install pass on every start so servers update ([#308](https://github.com/briggleman/kraken/issues/308)) ([bac742c](https://github.com/briggleman/kraken/commit/bac742cf164cda86958ad6c9442dfc6c80071b9e))

## [0.49.0](https://github.com/briggleman/kraken/compare/v0.48.0...v0.49.0) (2026-09-14)


### Features

* **web:** download files and folders from the files tab ([#305](https://github.com/briggleman/kraken/issues/305)) ([cf587a0](https://github.com/briggleman/kraken/commit/cf587a07fc01d773570657d957b5a4e63dfcf1a2))

## [0.48.0](https://github.com/briggleman/kraken/compare/v0.47.2...v0.48.0) (2026-09-14)


### Features

* **agent:** weekly prune of dangling game-server images ([#303](https://github.com/briggleman/kraken/issues/303)) ([7577577](https://github.com/briggleman/kraken/commit/75775777c8fe1ccf1870c7c4484ce6e857d04b27))


### Bug Fixes

* **agent:** derive --service start/status paths from the registered service command line ([#301](https://github.com/briggleman/kraken/issues/301)) ([36e1064](https://github.com/briggleman/kraken/commit/36e1064752b622e3cc924971ca0cdb5026efeec6))
* **agent:** pull the image on install and start, falling back to the local copy ([#300](https://github.com/briggleman/kraken/issues/300)) ([c5e6bb2](https://github.com/briggleman/kraken/commit/c5e6bb2c6213134bd0999401e773fadaad3f36c1))

## [0.47.2](https://github.com/briggleman/kraken/compare/v0.47.1...v0.47.2) (2026-09-14)


### Bug Fixes

* **panel:** reconnect the console stream after a server restart ([#298](https://github.com/briggleman/kraken/issues/298)) ([9191825](https://github.com/briggleman/kraken/commit/9191825ad689f85d1eb9c089e9cd7d0797b7271c))

## [0.47.1](https://github.com/briggleman/kraken/compare/v0.47.0...v0.47.1) (2026-09-14)


### Bug Fixes

* **specs:** key the dragonwilds roster on the matcher session lines ([#296](https://github.com/briggleman/kraken/issues/296)) ([a6256ff](https://github.com/briggleman/kraken/commit/a6256ff4b717b6c9533f01b45ae8227e77107b23))

## [0.47.0](https://github.com/briggleman/kraken/compare/v0.46.0...v0.47.0) (2026-09-14)


### Features

* **specs:** read the dragonwilds roster from its console log ([#293](https://github.com/briggleman/kraken/issues/293)) ([def0575](https://github.com/briggleman/kraken/commit/def0575c56b335533be23dc6241762f0540a7293))
* **specs:** read the enshrouded roster from its console log ([#295](https://github.com/briggleman/kraken/issues/295)) ([dec9f44](https://github.com/briggleman/kraken/commit/dec9f44b86e2cf12bdf9da72ef8796f6b86e60a8))

## [0.46.0](https://github.com/briggleman/kraken/compare/v0.45.0...v0.46.0) (2026-09-14)


### Features

* **web:** delete files and folders from the files tab ([#291](https://github.com/briggleman/kraken/issues/291)) ([22490f2](https://github.com/briggleman/kraken/commit/22490f2effb728dbdcd92bd04ae8aba026714a64))

## [0.45.0](https://github.com/briggleman/kraken/compare/v0.44.1...v0.45.0) (2026-09-12)


### Features

* **panel:** keep the install log after completion and surface the crash exit code ([11ef540](https://github.com/briggleman/kraken/commit/11ef5402c3f7954020c76cb721e381ee61aab182))
* **specs:** add windows-native platform to the dragonwilds spec ([b8c1f50](https://github.com/briggleman/kraken/commit/b8c1f50436de54015aa1643d35e14fb6e6aa1add))


### Bug Fixes

* **agent:** guard windows steamcmd installs against the self-update relaunch ([3890ae4](https://github.com/briggleman/kraken/commit/3890ae46f411bd1e78dfe4e0d790e79da1bb8895))
* **web:** keep long console and spec lines from stalling the main thread ([54b5f5d](https://github.com/briggleman/kraken/commit/54b5f5d81d04d0394092123c48f8bfc9aa770d8d))
* **web:** keep new-server edits across fleet refreshes ([#277](https://github.com/briggleman/kraken/issues/277)) ([3bd5b2e](https://github.com/briggleman/kraken/commit/3bd5b2e73940c65f9928f2e0e93333553658b586))

## [0.44.1](https://github.com/briggleman/kraken/compare/v0.44.0...v0.44.1) (2026-09-11)


### Performance Improvements

* **web:** take the per-frame blur and blend passes out of the ambient backdrop ([#274](https://github.com/briggleman/kraken/issues/274)) ([576f2ee](https://github.com/briggleman/kraken/commit/576f2eed745cbf856c02698ba008ec2188a7fbb8))

## [0.44.0](https://github.com/briggleman/kraken/compare/v0.43.0...v0.44.0) (2026-09-11)


### Features

* **web:** colour the spec editor's punctuation as a green scaffold ([#270](https://github.com/briggleman/kraken/issues/270)) ([fd1aaa9](https://github.com/briggleman/kraken/commit/fd1aaa91c46599a99e8a5dd07080fa332d8b3f74))


### Bug Fixes

* **agent:** relaunch the windows service after self-update with our own helper ([#272](https://github.com/briggleman/kraken/issues/272)) ([73e9bc3](https://github.com/briggleman/kraken/commit/73e9bc36f3c27efe7f6138ac4eab3e777784bdb6))
* **web:** keep the json|yaml switch above the spec editor overlay ([#268](https://github.com/briggleman/kraken/issues/268)) ([1bd7b2e](https://github.com/briggleman/kraken/commit/1bd7b2eca186ab7897db16c06041f536dd0137cd))

## [0.43.0](https://github.com/briggleman/kraken/compare/v0.42.0...v0.43.0) (2026-09-11)


### Features

* **web:** denser node-band meters (72 cols) + spec-editor syntax palette ([#265](https://github.com/briggleman/kraken/issues/265)) ([a71db4b](https://github.com/briggleman/kraken/commit/a71db4bdd5c4886ff3195a4471b8a3aa5b3642a7))
* **web:** render the abyssal syntax highlight in the spec code editor ([#267](https://github.com/briggleman/kraken/issues/267)) ([8558c99](https://github.com/briggleman/kraken/commit/8558c99473e13788634a6e2ef814d69e8f2c93c1))

## [0.42.0](https://github.com/briggleman/kraken/compare/v0.41.0...v0.42.0) (2026-09-11)


### Features

* backup retention (keep 5) and drill-in depth for [#126](https://github.com/briggleman/kraken/issues/126) ([#261](https://github.com/briggleman/kraken/issues/261)) ([d9cee43](https://github.com/briggleman/kraken/commit/d9cee4308fa599974e18dbcc09901f2751afc268))
* node link metric, occupancy heat rails, full-width specs footer ([#256](https://github.com/briggleman/kraken/issues/256)) ([abd40a0](https://github.com/briggleman/kraken/commit/abd40a0c535fc61d6f6b794bab78299d07746e98))
* **web:** backup detail shows captured globs and the mirror target ([#263](https://github.com/briggleman/kraken/issues/263)) ([4203073](https://github.com/briggleman/kraken/commit/4203073a76c3004a33c00fbcc5fb70997b391d03))


### Bug Fixes

* **deps:** bump x/crypto to v0.56.0 for two reachable SSH DoS advisories ([#260](https://github.com/briggleman/kraken/issues/260)) ([7615816](https://github.com/briggleman/kraken/commit/7615816a03d061dfd338f51ad848ba71bff13e63))

## [0.41.0](https://github.com/briggleman/kraken/compare/v0.40.0...v0.41.0) (2026-09-10)


### Features

* **web:** deep-linkable server URLs ([#254](https://github.com/briggleman/kraken/issues/254)) ([97b15e9](https://github.com/briggleman/kraken/commit/97b15e94aa1478a96c4321e041f3db4c78badf02))

## [0.40.0](https://github.com/briggleman/kraken/compare/v0.39.1...v0.40.0) (2026-09-10)


### Features

* **panel:** seed the bundled catalog on first boot ([#251](https://github.com/briggleman/kraken/issues/251)) ([f326e84](https://github.com/briggleman/kraken/commit/f326e8428ac4431cf69398480da1992d4fd0929e))


### Bug Fixes

* **agent:** restore reproduces the archived state — stop-guarded, staged, mode-preserving ([#252](https://github.com/briggleman/kraken/issues/252)) ([500e9e1](https://github.com/briggleman/kraken/commit/500e9e12ee3ce7c869d71feadf39218233b592a6))

## [0.39.1](https://github.com/briggleman/kraken/compare/v0.39.0...v0.39.1) (2026-09-10)


### Bug Fixes

* **web:** restore the json|yaml switch in the spec code editor ([#249](https://github.com/briggleman/kraken/issues/249)) ([8302be3](https://github.com/briggleman/kraken/commit/8302be33af7a80296669392064429aecefb980bd))

## [0.39.0](https://github.com/briggleman/kraken/compare/v0.38.2...v0.39.0) (2026-09-10)


### Features

* **specs:** per-spec backup globs — capture saves, not the install tree ([#247](https://github.com/briggleman/kraken/issues/247)) ([6dad11d](https://github.com/briggleman/kraken/commit/6dad11d301f867a8c4429b76e5790f87860e1a73))


### Bug Fixes

* **agent:** persist backup-failure records across agent restarts ([#246](https://github.com/briggleman/kraken/issues/246)) ([cc608ce](https://github.com/briggleman/kraken/commit/cc608ce3f4585eec1bfb89fa72f7210b0ce63021))
* **agent:** verify backup targets on operator save, not on every reconcile ([#244](https://github.com/briggleman/kraken/issues/244)) ([5c509ef](https://github.com/briggleman/kraken/commit/5c509ef6cbd9d224c6e4c647abdb3f5b7667e7fb))

## [0.38.2](https://github.com/briggleman/kraken/compare/v0.38.1...v0.38.2) (2026-09-10)


### Bug Fixes

* **agent:** tunnel-mode agents survive inbound-port conflicts and report them ([#241](https://github.com/briggleman/kraken/issues/241)) ([1b8d1b7](https://github.com/briggleman/kraken/commit/1b8d1b7ac708aedf7e18cbb1cb518b9f0d5423bd))

## [0.38.1](https://github.com/briggleman/kraken/compare/v0.38.0...v0.38.1) (2026-09-10)


### Bug Fixes

* **agent:** self-update restart no longer depends on the SCM failure budget ([#240](https://github.com/briggleman/kraken/issues/240)) ([3ee34bb](https://github.com/briggleman/kraken/commit/3ee34bb090e64f7dc40edac6b0c5ad08c28be1e9))

## [0.38.0](https://github.com/briggleman/kraken/compare/v0.37.6...v0.38.0) (2026-09-10)


### Features

* **agent:** smb backup target and replication mirror ([#238](https://github.com/briggleman/kraken/issues/238)) ([863d774](https://github.com/briggleman/kraken/commit/863d7744c63a4db28ae864a6aa27bde2b51d8697))

## [0.37.6](https://github.com/briggleman/kraken/compare/v0.37.5...v0.37.6) (2026-09-10)


### Bug Fixes

* **panel:** don't adopt the panel's own NAT gateway as a node's LAN host ([#234](https://github.com/briggleman/kraken/issues/234)) ([92aa5a3](https://github.com/briggleman/kraken/commit/92aa5a362c789569696efb3b76dc409bd6dfa259))

## [0.37.5](https://github.com/briggleman/kraken/compare/v0.37.4...v0.37.5) (2026-09-09)


### Bug Fixes

* **panel:** track the node's LAN host; stop forwarding to a stale public_host ([#232](https://github.com/briggleman/kraken/issues/232)) ([79ed817](https://github.com/briggleman/kraken/commit/79ed817bc7ebc64089c70fab32eba7574fc68aa9))

## [0.37.4](https://github.com/briggleman/kraken/compare/v0.37.3...v0.37.4) (2026-09-09)


### Bug Fixes

* **web:** make dns hostname/srv fields editable and resync toggles on failure ([#230](https://github.com/briggleman/kraken/issues/230)) ([8e7a1c8](https://github.com/briggleman/kraken/commit/8e7a1c8ee23c1cced1729abc971c7e650bf7a040))

## [0.37.3](https://github.com/briggleman/kraken/compare/v0.37.2...v0.37.3) (2026-09-09)


### Bug Fixes

* **agent:** archive live and symlinked data dirs without failing ([#228](https://github.com/briggleman/kraken/issues/228)) ([bc37245](https://github.com/briggleman/kraken/commit/bc372456120bf9dc969d36e2a9b94b63d8754ba5))
* **agent:** report why a backup failed ([#227](https://github.com/briggleman/kraken/issues/227)) ([a648b27](https://github.com/briggleman/kraken/commit/a648b270831df5963208b9fdeb2534f71898c9af))

## [0.37.2](https://github.com/briggleman/kraken/compare/v0.37.1...v0.37.2) (2026-09-07)


### Bug Fixes

* **specs:** enshrouded auth via userGroups and the single-port config ([#216](https://github.com/briggleman/kraken/issues/216)) ([1c440b5](https://github.com/briggleman/kraken/commit/1c440b58f45d90fa3042526f31eced76181bdc65))

## [0.37.1](https://github.com/briggleman/kraken/compare/v0.37.0...v0.37.1) (2026-09-07)


### Bug Fixes

* **specs:** point the seed specs at the real steam images ([#209](https://github.com/briggleman/kraken/issues/209)) ([9cc5940](https://github.com/briggleman/kraken/commit/9cc594005dfc97c32d08aca236a64d9ea9a512ab))
* **web:** stack sheets by open order and make the spec editor actually save ([#208](https://github.com/briggleman/kraken/issues/208)) ([8391cf3](https://github.com/briggleman/kraken/commit/8391cf357ca0054b7251d6d6932d6e6a39348082))

## [0.37.0](https://github.com/briggleman/kraken/compare/v0.36.0...v0.37.0) (2026-09-01)


### Features

* **web:** the wizard drops its manual catalog step and promotes every skip ([#205](https://github.com/briggleman/kraken/issues/205)) ([06a34f9](https://github.com/briggleman/kraken/commit/06a34f9f3a31c3b2eafe711f3d5c3701016b951c))

## [0.36.0](https://github.com/briggleman/kraken/compare/v0.35.0...v0.36.0) (2026-09-01)


### Features

* **agent:** make the SCM config inspectable with --service status ([#199](https://github.com/briggleman/kraken/issues/199)) ([252f7f5](https://github.com/briggleman/kraken/commit/252f7f53ee212adc7d840eb479757361bca90492))

## [0.35.0](https://github.com/briggleman/kraken/compare/v0.34.5...v0.35.0) (2026-09-01)


### Features

* **web:** a resting metric gives up its ink ([#191](https://github.com/briggleman/kraken/issues/191)) ([68389bf](https://github.com/briggleman/kraken/commit/68389bfa808b88a5d7df00063b95740b020b2d04))
* **web:** determinate progress fill for the pushing chip ([#187](https://github.com/briggleman/kraken/issues/187)) ([292e6c4](https://github.com/briggleman/kraken/commit/292e6c483959f933eef64e66af4745ed920ac416))

## [0.34.5](https://github.com/briggleman/kraken/compare/v0.34.4...v0.34.5) (2026-09-01)


### Bug Fixes

* **agent:** re-assert windows service recovery on every install run ([#188](https://github.com/briggleman/kraken/issues/188)) ([a384dff](https://github.com/briggleman/kraken/commit/a384dffdd40edf60c5308940c16626c0451adecd))

## [0.34.4](https://github.com/briggleman/kraken/compare/v0.34.3...v0.34.4) (2026-09-01)


### Bug Fixes

* **panel:** restore SHA-aware agent-update preflight ([#186](https://github.com/briggleman/kraken/issues/186)) ([02fac4d](https://github.com/briggleman/kraken/commit/02fac4dcf928b992229821addb1be3ee23a7e688))

## [0.34.3](https://github.com/briggleman/kraken/compare/v0.34.2...v0.34.3) (2026-08-31)


### Bug Fixes

* **web:** a wordless refusal must still look failed ([#182](https://github.com/briggleman/kraken/issues/182)) ([d7fee11](https://github.com/briggleman/kraken/commit/d7fee11cf173c528649608414fde46e281ca5432)), closes [#159](https://github.com/briggleman/kraken/issues/159)

## [0.34.2](https://github.com/briggleman/kraken/compare/v0.34.1...v0.34.2) (2026-08-31)


### Bug Fixes

* **agent:** report visible traffic when no interface classifies as physical ([#180](https://github.com/briggleman/kraken/issues/180)) ([eb767ee](https://github.com/briggleman/kraken/commit/eb767eeb94e8f648687b44c019cb7cdbf4fe8e14))

## [0.34.1](https://github.com/briggleman/kraken/compare/v0.34.0...v0.34.1) (2026-08-31)


### Bug Fixes

* **web:** reset the agent chip's phase when its drift episode ends ([#176](https://github.com/briggleman/kraken/issues/176)) ([1388fdb](https://github.com/briggleman/kraken/commit/1388fdb3498cd348e9981b59a471102b716bd40c)), closes [#159](https://github.com/briggleman/kraken/issues/159)

## [0.34.0](https://github.com/briggleman/kraken/compare/v0.33.0...v0.34.0) (2026-08-31)


### Features

* **web:** the agent chip gets its five states ([#174](https://github.com/briggleman/kraken/issues/174)) ([bb610be](https://github.com/briggleman/kraken/commit/bb610bec79143653792a50ea1df37efd3b6fb11c)), closes [#159](https://github.com/briggleman/kraken/issues/159)

## [0.33.0](https://github.com/briggleman/kraken/compare/v0.32.0...v0.33.0) (2026-08-31)


### ⚠ BREAKING CHANGES

* **panel:** POST /nodes/{id}/agent-update returns 202 with a job body ({job_id, phase, bytes_sent, bytes_total}) instead of 200 with {from_version, to_version, restarting}. POST /nodes/agent-update-all is removed.

### Features

* **panel:** agent-update answers 202 and streams in the background ([#172](https://github.com/briggleman/kraken/issues/172)) ([d6a1e5a](https://github.com/briggleman/kraken/commit/d6a1e5ab526d78c95bb6831a68ee6eb4d446c5a5)), closes [#163](https://github.com/briggleman/kraken/issues/163)

## [0.32.0](https://github.com/briggleman/kraken/compare/v0.31.0...v0.32.0) (2026-08-31)


### Features

* **web:** lock a node to hold new placements ([#171](https://github.com/briggleman/kraken/issues/171)) ([49b8132](https://github.com/briggleman/kraken/commit/49b81329a1d712d2cf93f7d977b31e37194804da)), closes [#167](https://github.com/briggleman/kraken/issues/167)


### Bug Fixes

* **panel:** refuse to delete a node that still owns servers ([#169](https://github.com/briggleman/kraken/issues/169)) ([a6db82b](https://github.com/briggleman/kraken/commit/a6db82ba4dc28850e3c3aa8701b4df9e3d7930ad)), closes [#166](https://github.com/briggleman/kraken/issues/166)

## [0.31.0](https://github.com/briggleman/kraken/compare/v0.30.2...v0.31.0) (2026-08-31)


### Features

* **web:** delete a node, and re-mint an enrollment token ([#165](https://github.com/briggleman/kraken/issues/165)) ([61c5a40](https://github.com/briggleman/kraken/commit/61c5a4007d6a46f10f503bbe859849cd8d1da272))

## [0.30.2](https://github.com/briggleman/kraken/compare/v0.30.1...v0.30.2) (2026-08-31)


### Bug Fixes

* **deploy:** let the agent replace its own binary ([#162](https://github.com/briggleman/kraken/issues/162)) ([6119ade](https://github.com/briggleman/kraken/commit/6119ade5694f434bb24585dbc598841194cf4dce)), closes [#114](https://github.com/briggleman/kraken/issues/114)

## [0.30.1](https://github.com/briggleman/kraken/compare/v0.30.0...v0.30.1) (2026-08-31)


### Bug Fixes

* **panel:** report the agent's refusal, not "stream binary: EOF" ([#160](https://github.com/briggleman/kraken/issues/160)) ([0169b09](https://github.com/briggleman/kraken/commit/0169b098a7d09c0a6987ddaf2ff09c85635feb24)), closes [#114](https://github.com/briggleman/kraken/issues/114)

## [0.30.0](https://github.com/briggleman/kraken/compare/v0.29.0...v0.30.0) (2026-08-31)


### Features

* **web:** flag nodes whose agent the panel has outrun ([#156](https://github.com/briggleman/kraken/issues/156)) ([3c51892](https://github.com/briggleman/kraken/commit/3c518928f10d67e6db6942561e3bf8b7cb220a80))

## [0.29.0](https://github.com/briggleman/kraken/compare/v0.28.0...v0.29.0) (2026-08-28)


### Features

* **web:** animate the events floor as a continuous ticker ([#152](https://github.com/briggleman/kraken/issues/152)) ([53450e3](https://github.com/briggleman/kraken/commit/53450e345f9c86fcd80f1fcd1af3415ddba46ef9))
* **web:** sftp connection details from the station strip ([#155](https://github.com/briggleman/kraken/issues/155)) ([cd9bf0f](https://github.com/briggleman/kraken/commit/cd9bf0f9d7f11cebb23da04b9d7a052616c718ee))

## [0.28.0](https://github.com/briggleman/kraken/compare/v0.27.0...v0.28.0) (2026-08-28)


### Features

* rename a node from node settings ([#148](https://github.com/briggleman/kraken/issues/148)) ([5179f0c](https://github.com/briggleman/kraken/commit/5179f0c00e4969b4d76e1b8ddcb8fed375ce9dd4))


### Bug Fixes

* honor memory_mb when creating a server ([#149](https://github.com/briggleman/kraken/issues/149)) ([739b886](https://github.com/briggleman/kraken/commit/739b886d547a628207ee1263a1f35df26a0f6bb2))

## [0.27.0](https://github.com/briggleman/kraken/compare/v0.26.1...v0.27.0) (2026-08-28)


### Features

* report real node host vitals on the node bands ([#142](https://github.com/briggleman/kraken/issues/142)) ([995e41f](https://github.com/briggleman/kraken/commit/995e41f86ab7a3f8a019276ba35337b3e9c285ea)), closes [#128](https://github.com/briggleman/kraken/issues/128)

## [0.26.1](https://github.com/briggleman/kraken/compare/v0.26.0...v0.26.1) (2026-08-27)


### Bug Fixes

* **agent:** reject peer-agent certs on the gRPC listener ([#138](https://github.com/briggleman/kraken/issues/138)) ([6ddd8be](https://github.com/briggleman/kraken/commit/6ddd8bed0a2aa9b62c583f5ad8de3d9f76e215b5))

## [0.26.0](https://github.com/briggleman/kraken/compare/v0.25.1...v0.26.0) (2026-08-27)


### Features

* **web:** port the panel UI to Svelte 5, generated from the design mock ([#134](https://github.com/briggleman/kraken/issues/134)) ([135e123](https://github.com/briggleman/kraken/commit/135e123c2e4615daeca61bd027bfc24412f0b101))

## [0.25.1](https://github.com/briggleman/kraken/compare/v0.25.0...v0.25.1) (2026-08-27)


### Bug Fixes

* **images:** add xz-utils to steam-base so Factorio can install ([30a5928](https://github.com/briggleman/kraken/commit/30a5928ee8c84c522f005e106b997f44b7fd3a92)), closes [#132](https://github.com/briggleman/kraken/issues/132)

## [0.25.0](https://github.com/briggleman/kraken/compare/v0.24.0...v0.25.0) (2026-08-20)


### Features

* **specs:** enable Enshrouded on Linux nodes via Wine ([#120](https://github.com/briggleman/kraken/issues/120)) ([c73d81c](https://github.com/briggleman/kraken/commit/c73d81c06a9b7d671155ffaa2e32afc5b47af251))


### Bug Fixes

* **deploy:** embed all agent platforms in the panel image ([#123](https://github.com/briggleman/kraken/issues/123)) ([5c3a77c](https://github.com/briggleman/kraken/commit/5c3a77cbe8958c4444416ae3ab903a702f26a184))
* **panel:** drop the racy first-contact reconcile on node registration ([#121](https://github.com/briggleman/kraken/issues/121)) ([eefe53c](https://github.com/briggleman/kraken/commit/eefe53c479be1aa51e365360360f9327e516e4ef))

## [0.24.0](https://github.com/briggleman/kraken/compare/v0.23.1...v0.24.0) (2026-08-20)


### Features

* cordon nodes, fleet agent updates, tunnel SFTP proxy, and skew/registration/stream fixes ([#118](https://github.com/briggleman/kraken/issues/118)) ([d5c9243](https://github.com/briggleman/kraken/commit/d5c9243b09873882fb37d1ecbc4b87d5338c161e))

## [0.23.1](https://github.com/briggleman/kraken/compare/v0.23.0...v0.23.1) (2026-08-20)


### Bug Fixes

* **agent:** make SCM recovery restart the service on error exits ([#114](https://github.com/briggleman/kraken/issues/114)) ([36c7b5f](https://github.com/briggleman/kraken/commit/36c7b5f5d87db955c269c9a23c01060f6a805f7a))
* **web:** register tunnel nodes with the OS chosen in the add-node dialog ([#117](https://github.com/briggleman/kraken/issues/117)) ([27975c2](https://github.com/briggleman/kraken/commit/27975c26690321a8b357bd39929c0a566e6e5605))
* **web:** resolve the add-node flow when the node lands partial ([#116](https://github.com/briggleman/kraken/issues/116)) ([53fa99d](https://github.com/briggleman/kraken/commit/53fa99d96d03647016dbae01d3f3fe4907fb655a))

## [0.23.0](https://github.com/briggleman/kraken/compare/v0.22.2...v0.23.0) (2026-08-20)


### Features

* **web:** confirm node onboarding success with a clear done state ([#113](https://github.com/briggleman/kraken/issues/113)) ([04057e0](https://github.com/briggleman/kraken/commit/04057e0e5e220e934d102e23ab43e8b66856bcc1))
* **web:** default new node enrollment to tunnel mode ([#110](https://github.com/briggleman/kraken/issues/110)) ([0ca2e71](https://github.com/briggleman/kraken/commit/0ca2e71d49fa5c6baa950b8b5383fa9dc774d6b9))

## [0.22.2](https://github.com/briggleman/kraken/compare/v0.22.1...v0.22.2) (2026-08-20)


### Bug Fixes

* **web:** drop navbar duplicates from the user menu ([#108](https://github.com/briggleman/kraken/issues/108)) ([5b87710](https://github.com/briggleman/kraken/commit/5b8771083212280ef1f72d2be268ad86ca1cbf20))

## [0.22.1](https://github.com/briggleman/kraken/compare/v0.22.0...v0.22.1) (2026-08-19)


### Bug Fixes

* surface install failures and make placement pinning real ([#103](https://github.com/briggleman/kraken/issues/103)) ([0c6f8b6](https://github.com/briggleman/kraken/commit/0c6f8b651b7daa4e9c2ba36eaa167088f76603fc))

## [0.22.0](https://github.com/briggleman/kraken/compare/v0.21.0...v0.22.0) (2026-08-19)


### Features

* flip an existing node between direct and tunnel modes ([#101](https://github.com/briggleman/kraken/issues/101)) ([46c7ccf](https://github.com/briggleman/kraken/commit/46c7ccf4f881a149c0fdf7f79cf6befdc4117810))

## [0.21.0](https://github.com/briggleman/kraken/compare/v0.20.0...v0.21.0) (2026-08-19)


### Features

* reverse-connection tunnel mode - nodes need zero inbound ports ([#85](https://github.com/briggleman/kraken/issues/85)) ([4d43629](https://github.com/briggleman/kraken/commit/4d436299065d7257461ae2f309a60743d202d69b))

## [0.20.0](https://github.com/briggleman/kraken/compare/v0.19.0...v0.20.0) (2026-08-19)


### Features

* **web:** fleet header nav with live status cluster and instrument surfaces ([#82](https://github.com/briggleman/kraken/issues/82)) ([0261329](https://github.com/briggleman/kraken/commit/026132901f42d9154baa509ba36dad9b9d438b21))

## [0.19.0](https://github.com/briggleman/kraken/compare/v0.18.0...v0.19.0) (2026-08-18)


### Features

* panel-pushed agent self-update with automatic rollback ([#80](https://github.com/briggleman/kraken/issues/80)) ([aa0bb2e](https://github.com/briggleman/kraken/commit/aa0bb2ee032a30a99ad46af4c13a13eb6f2129c7))

## [0.18.0](https://github.com/briggleman/kraken/compare/v0.17.0...v0.18.0) (2026-08-18)


### Features

* one-command Windows agent install ([#77](https://github.com/briggleman/kraken/issues/77)) ([acfa86d](https://github.com/briggleman/kraken/commit/acfa86d613da367cdff8113c94ea683be38e0d42))

## [0.17.0](https://github.com/briggleman/kraken/compare/v0.16.0...v0.17.0) (2026-08-18)


### Features

* **agent:** run as a native Windows service ([#76](https://github.com/briggleman/kraken/issues/76)) ([a15127f](https://github.com/briggleman/kraken/commit/a15127fb75526ccdf15b9e7a075cea368dd5491b))

## [0.16.0](https://github.com/briggleman/kraken/compare/v0.15.2...v0.16.0) (2026-08-18)


### Features

* single-command remote agent enrollment ([#74](https://github.com/briggleman/kraken/issues/74)) ([c1f69c0](https://github.com/briggleman/kraken/commit/c1f69c069135ba7aa9296e7fc7783694a48afbe0))

## [0.15.2](https://github.com/briggleman/kraken/compare/v0.15.1...v0.15.2) (2026-08-11)


### Bug Fixes

* **deps:** bump grpc-go to 1.82.1 and x/text to 0.39.0 ([#71](https://github.com/briggleman/kraken/issues/71)) ([7750c3f](https://github.com/briggleman/kraken/commit/7750c3fa0e1174b539bb79d9eb0918f35c7ae329))

## [0.15.1](https://github.com/briggleman/kraken/compare/v0.15.0...v0.15.1) (2026-08-11)


### Bug Fixes

* **web:** bump react-router to 7.18.2 and clear npm advisories ([#70](https://github.com/briggleman/kraken/issues/70)) ([543c222](https://github.com/briggleman/kraken/commit/543c2229c7cb3eea37b8b4cbe22faddd43e1d7e9))

## [0.15.0](https://github.com/briggleman/kraken/compare/v0.14.2...v0.15.0) (2026-08-03)


### Features

* **panel:** content security policy and hardened response headers ([#67](https://github.com/briggleman/kraken/issues/67)) ([ba8bb35](https://github.com/briggleman/kraken/commit/ba8bb355e72ddc6ef20a2ac299376cf1dc201550))
* **ui:** self-host the brand faces instead of fetching Google Fonts ([#68](https://github.com/briggleman/kraken/issues/68)) ([2c11530](https://github.com/briggleman/kraken/commit/2c11530c7cabeb6591a3360b18bd0cd126834e92))

## [0.14.2](https://github.com/briggleman/kraken/compare/v0.14.1...v0.14.2) (2026-08-03)


### Bug Fixes

* **ui:** show a crashed server's last output instead of a dead end ([#65](https://github.com/briggleman/kraken/issues/65)) ([a20ac1b](https://github.com/briggleman/kraken/commit/a20ac1b308aaa730572cf0705654a5ec2709184b))

## [0.14.1](https://github.com/briggleman/kraken/compare/v0.14.0...v0.14.1) (2026-08-03)


### Bug Fixes

* **ui:** stop the fleet dashboard reporting state it does not have ([#63](https://github.com/briggleman/kraken/issues/63)) ([897e3e7](https://github.com/briggleman/kraken/commit/897e3e7f4aac76ae5dd6ee06935c923664ab5aaa))

## [0.14.0](https://github.com/briggleman/kraken/compare/v0.13.0...v0.14.0) (2026-07-31)


### Features

* **ui:** show agent version on /nodes and a panel version stamp ([#57](https://github.com/briggleman/kraken/issues/57)) ([5b0a91d](https://github.com/briggleman/kraken/commit/5b0a91d46dc77c6585cb3d373966ba5d170b2e0a))

## [0.13.0](https://github.com/briggleman/kraken/compare/v0.12.0...v0.13.0) (2026-07-31)


### Features

* **nodes:** tri-state health (online/partial/offline) + watchdog re-adoption ([#52](https://github.com/briggleman/kraken/issues/52)) ([#55](https://github.com/briggleman/kraken/issues/55)) ([f0c2883](https://github.com/briggleman/kraken/commit/f0c288303d6d6b5d18da0d14c8f6ec74ebe237b4))

## [0.12.0](https://github.com/briggleman/kraken/compare/v0.11.1...v0.12.0) (2026-07-31)


### Features

* **agent:** config file, flags, and a --root layout ([#49](https://github.com/briggleman/kraken/issues/49)) ([#51](https://github.com/briggleman/kraken/issues/51)) ([06b9365](https://github.com/briggleman/kraken/commit/06b936555e2c935808a6025c9d21f50fc0237611))

## [0.11.1](https://github.com/briggleman/kraken/compare/v0.11.0...v0.11.1) (2026-07-30)


### Bug Fixes

* **agent:** resolve bind-mount sources against the host, not the Agent ([#48](https://github.com/briggleman/kraken/issues/48)) ([a51c80d](https://github.com/briggleman/kraken/commit/a51c80db2bf4087b9dc0ab36733f063ccb39f6ba))

## [0.11.0](https://github.com/briggleman/kraken/compare/v0.10.0...v0.11.0) (2026-07-30)


### Features

* specs list view with hero art and neutral platform marks ([#45](https://github.com/briggleman/kraken/issues/45)) ([55cf798](https://github.com/briggleman/kraken/commit/55cf798e666b7272dde8a0a0922514bfa4d14b29))

## [0.10.0](https://github.com/briggleman/kraken/compare/v0.9.0...v0.10.0) (2026-07-10)


### Features

* uniform create wizard, unified settings tab with hot_reload-aware messaging ([#42](https://github.com/briggleman/kraken/issues/42)) ([6b8d967](https://github.com/briggleman/kraken/commit/6b8d96734c3826fa5009df1616ad7d6ecb7cd155))

## [0.9.0](https://github.com/briggleman/kraken/compare/v0.8.3...v0.9.0) (2026-07-10)


### Features

* node capacity editing, eligible-node placement filter, default port ranges, per-node scheduler errors ([#40](https://github.com/briggleman/kraken/issues/40)) ([9ad7125](https://github.com/briggleman/kraken/commit/9ad7125ff7603df6ec05a4ac2a377bf8a34bdd8c))

## [0.8.3](https://github.com/briggleman/kraken/compare/v0.8.2...v0.8.3) (2026-07-09)


### Bug Fixes

* **enroll:** agent reports its port; registration prefill is IP-first ([#37](https://github.com/briggleman/kraken/issues/37)) ([6d2c429](https://github.com/briggleman/kraken/commit/6d2c42925111d619801fc580fe8fb424174acb71))

## [0.8.2](https://github.com/briggleman/kraken/compare/v0.8.1...v0.8.2) (2026-07-09)


### Bug Fixes

* **ui:** unified node-connect flow, FontAwesome platform icons, footer kraken ([#35](https://github.com/briggleman/kraken/issues/35)) ([ed55dca](https://github.com/briggleman/kraken/commit/ed55dcabcf0f37e332f3782f30730f81ad39a7bd))

## [0.8.1](https://github.com/briggleman/kraken/compare/v0.8.0...v0.8.1) (2026-07-09)


### Bug Fixes

* **setup:** latch onboarding completion + restrict /setup to internal networks ([#33](https://github.com/briggleman/kraken/issues/33)) ([c0541e2](https://github.com/briggleman/kraken/commit/c0541e2b602b900e649781be4365cc235ccfb42f))

## [0.8.0](https://github.com/briggleman/kraken/compare/v0.7.0...v0.8.0) (2026-07-09)


### Features

* **wine:** steam-wine image — Windows-only games on Linux nodes ([#30](https://github.com/briggleman/kraken/issues/30)) ([2c26cd8](https://github.com/briggleman/kraken/commit/2c26cd804ca4706a3290f76a5e67234489932987))

## [0.7.0](https://github.com/briggleman/kraken/compare/v0.6.0...v0.7.0) (2026-07-09)


### Features

* **mtls:** automatic agent cert rotation over the reconcile channel ([#28](https://github.com/briggleman/kraken/issues/28)) ([6e47746](https://github.com/briggleman/kraken/commit/6e477465092bbcfb835ebe5cab0dbe5ec9f07e69))

## [0.6.0](https://github.com/briggleman/kraken/compare/v0.5.1...v0.6.0) (2026-07-09)


### ⚠ BREAKING CHANGES

* **setup:** the gRPC package renamed cthulhu.agent.v1 → kraken.agent.v1, changing every Panel↔Agent RPC path. Upgrade the Panel and all Agents together; mixed versions fail with 'unknown method'. Certificates and persisted data are unaffected.

### Features

* **setup:** remote-node onboarding overhaul + mTLS debug logging ([2951867](https://github.com/briggleman/kraken/commit/295186751d058d6a9afc43d96f6304726921b4f1))

## [0.5.1](https://github.com/briggleman/kraken/compare/v0.5.0...v0.5.1) (2026-07-09)


### Bug Fixes

* **deploy:** panel-state volume must be nonroot-owned ([#23](https://github.com/briggleman/kraken/issues/23)) ([bcf372f](https://github.com/briggleman/kraken/commit/bcf372f95382e91c449a9ea58524b4b308ff7c01))
* **panel:** keep auto-signed client cert in memory, drop panel-init sidecar ([#25](https://github.com/briggleman/kraken/issues/25)) ([d0199b1](https://github.com/briggleman/kraken/commit/d0199b1aa9d1f3e85a05567cc618236d8ff5a02e))

## [0.5.0](https://github.com/briggleman/kraken/compare/v0.4.0...v0.5.0) (2026-07-08)


### Features

* **panel:** auto-sign Panel client cert so mTLS is on by default ([#21](https://github.com/briggleman/kraken/issues/21)) ([a3522d1](https://github.com/briggleman/kraken/commit/a3522d18a27ac8bf368e76a6c1eb4f11c978b51a))
* **web:** merge Wine into platform dropdown + tabbed agent-install docs ([#22](https://github.com/briggleman/kraken/issues/22)) ([737b027](https://github.com/briggleman/kraken/commit/737b0275462da705f5dc4f885418dcfa778f3b67))


### Bug Fixes

* **ci:** chain release-binaries + release-images inline from release-please ([#18](https://github.com/briggleman/kraken/issues/18)) ([c55e65d](https://github.com/briggleman/kraken/commit/c55e65d54496daeda5f5bee55c3a401406af12ee))

## [0.4.0](https://github.com/briggleman/kraken/compare/v0.3.1...v0.4.0) (2026-07-08)


### Features

* **agent:** auto-enroll co-located Agent so mTLS is on by default ([#16](https://github.com/briggleman/kraken/issues/16)) ([c4c62cb](https://github.com/briggleman/kraken/commit/c4c62cb2bf935aab53a937aec4cbbbe3e89240ca))


### Bug Fixes

* **server:** gate power actions on install state + add reinstall endpoint ([#14](https://github.com/briggleman/kraken/issues/14)) ([7512b52](https://github.com/briggleman/kraken/commit/7512b52b8cca5ed04beaa06168289164b2bd5c03))

## [0.3.1](https://github.com/briggleman/kraken/compare/v0.3.0...v0.3.1) (2026-07-08)


### Bug Fixes

* **agent:** refuse plaintext gRPC on non-loopback + safe-by-default binds ([#11](https://github.com/briggleman/kraken/issues/11)) ([2194f20](https://github.com/briggleman/kraken/commit/2194f20400461890b79892569468bc81d05a2137))

## [0.3.0](https://github.com/briggleman/kraken/compare/v0.2.0...v0.3.0) (2026-07-08)


### Features

* simplify deployment (single-binary, docker compose, install.sh) ([#7](https://github.com/briggleman/kraken/issues/7)) ([2c624e3](https://github.com/briggleman/kraken/commit/2c624e3f057914e288cb53bcbbeb30c3fd52f250))

## [0.2.0](https://github.com/briggleman/kraken/compare/v0.1.0...v0.2.0) (2026-07-07)


### Features

* **ci:** release-binaries workflow + social preview + branch guidance ([ccea13a](https://github.com/briggleman/kraken/commit/ccea13a1c5e1c3fdb34e730a9843c7f6d0cb7bed))
* **ci:** release-binaries workflow + social preview + branch guidance ([ccea13a](https://github.com/briggleman/kraken/commit/ccea13a1c5e1c3fdb34e730a9843c7f6d0cb7bed))
* **ci:** release-binaries workflow + social preview + branch guidance ([cbea48e](https://github.com/briggleman/kraken/commit/cbea48e885614b7d700167095d6f3c09d477cd54))
* expand catalog, redesign add-a-game wizard, and automate releases ([3cd2fbc](https://github.com/briggleman/kraken/commit/3cd2fbcc83832c7c04ecffd7310604beb271b12b))


### Bug Fixes

* **security:** resolve high-severity CodeQL alerts ([b8ebd0b](https://github.com/briggleman/kraken/commit/b8ebd0b9dd468345290301bcbb2e0933bcfdf509))
* **security:** resolve high-severity CodeQL alerts ([b8ebd0b](https://github.com/briggleman/kraken/commit/b8ebd0b9dd468345290301bcbb2e0933bcfdf509))
* **security:** resolve high-severity CodeQL alerts ([7ac3905](https://github.com/briggleman/kraken/commit/7ac3905ff689adee661ffe846b14ad1884a424c9))
