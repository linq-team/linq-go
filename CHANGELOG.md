# Changelog

## [0.89.2](https://github.com/linq-team/linq-go/compare/v0.89.1...v0.89.2) (2026-12-31)


### Bug Fixes

* clarify location timestamp represents phone report time ([161c940](https://github.com/linq-team/linq-go/commit/161c940b4a0253bed5ee470af39958c371b2a20e))

## [0.89.1](https://github.com/linq-team/linq-go/compare/v0.89.0...v0.89.1) (2026-12-31)


### Bug Fixes

* clarify webhook target_url contains only scheme and host ([b0fd823](https://github.com/linq-team/linq-go/commit/b0fd823a49c93439b4fddfb8d5eb471dc23c6c6c))

## [0.89.0](https://github.com/linq-team/linq-go/compare/v0.88.1...v0.89.0) (2026-12-30)


### Features

* add line_type parameter to control imessage or rcs preference ([863fc39](https://github.com/linq-team/linq-go/commit/863fc398373578a547137f5403e7916595b34602))

## [0.88.1](https://github.com/linq-team/linq-go/compare/v0.88.0...v0.88.1) (2026-12-30)


### Chores

* update example request parameters in readme ([7cb9e9a](https://github.com/linq-team/linq-go/commit/7cb9e9a75bf675fbbbc94c7e618ce17c4c34e04a))

## [0.88.0](https://github.com/linq-team/linq-go/compare/v0.87.3...v0.88.0) (2026-12-30)


### Features

* add chat details to message failed webhook events ([bec4b1f](https://github.com/linq-team/linq-go/commit/bec4b1f9d1a63b2a4192c00d3034a80c8a5e11c8))

## [0.87.3](https://github.com/linq-team/linq-go/compare/v0.87.2...v0.87.3) (2026-12-29)


### Bug Fixes

* clarify imessage capability check behavior and error handling ([7fe44c3](https://github.com/linq-team/linq-go/commit/7fe44c3aad1ca8df8eba32550e3fac0c5013c0d3))

## [0.87.2](https://github.com/linq-team/linq-go/compare/v0.87.1...v0.87.2) (2026-12-29)


### Documentation

* clarify idempotency-key header usage; the body parameter is still supported for backward compatibility ([02c848e](https://github.com/linq-team/linq-go/commit/02c848e1ae348d48406c21b99672082cfefc8f98))

## [0.87.1](https://github.com/linq-team/linq-go/compare/v0.87.0...v0.87.1) (2026-12-29)


### Documentation

* add section about handling missing attachments in received messages ([c40635b](https://github.com/linq-team/linq-go/commit/c40635b7a6c20affcef5efd203e2cfc28382ed09))

## [0.87.0](https://github.com/linq-team/linq-go/compare/v0.86.0...v0.87.0) (2026-12-29)


### ⚠ BREAKING CHANGES

* send one idempotency key per call; set it in request options

### Features

* send one idempotency key per call; set it in request options ([3d87788](https://github.com/linq-team/linq-go/commit/3d877883dcc68de37f6e7a29161cb4cdad82bae6))

## [0.86.0](https://github.com/linq-team/linq-go/compare/v0.85.2...v0.86.0) (2026-12-29)


### Features

* add idempotency key support to send endpoints ([e245a64](https://github.com/linq-team/linq-go/commit/e245a649143802082882d72b898c419f06076e55))

## [0.85.2](https://github.com/linq-team/linq-go/compare/v0.85.1...v0.85.2) (2026-12-28)


### Bug Fixes

* remove unsupported mime types from file attachment docs ([f56b369](https://github.com/linq-team/linq-go/commit/f56b3697b7bec16a1f90380f216f19a930ad5034))

## [0.85.1](https://github.com/linq-team/linq-go/compare/v0.85.0...v0.85.1) (2026-12-28)


### Bug Fixes

* clarify messaging guidance for flagged delivery line status ([4d98208](https://github.com/linq-team/linq-go/commit/4d982080cb35f4f7028b3614fed593f1dee8d87c))

## [0.85.0](https://github.com/linq-team/linq-go/compare/v0.84.0...v0.85.0) (2026-12-22)


### Features

* improve routing header documentation for webhook delivery affinity ([bd97b37](https://github.com/linq-team/linq-go/commit/bd97b374435809bce8ff7cf97debd75b53ac5cfa))

## [0.84.0](https://github.com/linq-team/linq-go/compare/v0.83.0...v0.84.0) (2026-12-21)


### Features

* add rcs support to contact card sharing and management ([3efee59](https://github.com/linq-team/linq-go/commit/3efee593928e63339a682c1d0e415ba63209af71))

## [0.83.0](https://github.com/linq-team/linq-go/compare/v0.82.2...v0.83.0) (2026-12-18)


### Features

* clarify idempotency behavior for failed messages and media handling ([e7e5ab8](https://github.com/linq-team/linq-go/commit/e7e5ab8d68bac0343634c83d75794e73972b1996))

## [0.82.2](https://github.com/linq-team/linq-go/compare/v0.82.1...v0.82.2) (2026-12-17)


### Bug Fixes

* clarify attachment deletion behavior and cdn caching ([105f473](https://github.com/linq-team/linq-go/commit/105f473e658f0205869b212243d7e2033fceea70))

## [0.82.1](https://github.com/linq-team/linq-go/compare/v0.82.0...v0.82.1) (2026-12-17)


### Bug Fixes

* clarify group chat icon removal in update chat endpoint ([41144a4](https://github.com/linq-team/linq-go/commit/41144a44f2b81ffe1de9110df84c61216e24c4ee))

## [0.82.0](https://github.com/linq-team/linq-go/compare/v0.81.2...v0.82.0) (2026-12-14)


### Features

* clarify delivery receipts and multi-part media behavior for sms/rcs ([9a5417f](https://github.com/linq-team/linq-go/commit/9a5417fe7adb3339535677a1e7b55250af11533d))

## [0.81.2](https://github.com/linq-team/linq-go/compare/v0.81.1...v0.81.2) (2026-12-10)


### Bug Fixes

* regenerate sdks with updated release automation ([852b45f](https://github.com/linq-team/linq-go/commit/852b45f1246692a385a624af647ec880c11e677e))

## [0.81.1](https://github.com/linq-team/linq-go/compare/v0.81.0...v0.81.1) (2026-12-10)


### Chores

* update release workflow to use app-based authentication ([c7615b5](https://github.com/linq-team/linq-go/commit/c7615b546807bacba80d167da1162900e2690369))

## [0.81.0](https://github.com/linq-team/linq-go/compare/v0.80.1...v0.81.0) (2026-12-09)


### Features

* add rcs tapback emoji support details ([4849f80](https://github.com/linq-team/linq-go/commit/4849f80e9853a0113e2aee4c18216ccacabb1a9b))

## [0.80.1](https://github.com/linq-team/linq-go/compare/v0.80.0...v0.80.1) (2026-12-08)


### Bug Fixes

* extend webhook retry window from 30 minutes to 1 hour ([cd0f185](https://github.com/linq-team/linq-go/commit/cd0f1859ae0c32027cea800e5f3e7d5be9a712ce))

## [0.80.0](https://github.com/linq-team/linq-go/compare/v0.79.4...v0.80.0) (2026-12-08)


### Features

* add subject line support for messages ([9fc5771](https://github.com/linq-team/linq-go/commit/9fc5771b33f4a67d8c5709c1cd3a4594a5c76e39))

## [0.79.4](https://github.com/linq-team/linq-go/compare/v0.79.3...v0.79.4) (2026-12-07)


### Bug Fixes

* clarify message failure behavior and deprecate error code 4006 ([1e53891](https://github.com/linq-team/linq-go/commit/1e538917e9f90414f1b4ba2805ddb83510560ce1))

## [0.79.3](https://github.com/linq-team/linq-go/compare/v0.79.2...v0.79.3) (2026-12-04)


### Documentation

* add link card expiry information ([8270424](https://github.com/linq-team/linq-go/commit/8270424e4a8e427847d18bf177faf3520e11ded3))

## [0.79.2](https://github.com/linq-team/linq-go/compare/v0.79.1...v0.79.2) (2026-12-04)


### Bug Fixes

* remove calls api endpoints ([1f96eec](https://github.com/linq-team/linq-go/commit/1f96eec0abafd1b7f7c0d5fc7255c4d496d84abe))

## [0.79.1](https://github.com/linq-team/linq-go/compare/v0.79.0...v0.79.1) (2026-12-03)


### Bug Fixes

* clarify ephemeral messages retention to fixed 24-hour window ([ff9f175](https://github.com/linq-team/linq-go/commit/ff9f17521ae46c23e827b8fc54f51adae7b13a2c))

## [0.79.0](https://github.com/linq-team/linq-go/compare/v0.78.2...v0.79.0) (2026-12-02)


### Features

* clarify imessage media format conversions for inbound and outbound ([d91f1b1](https://github.com/linq-team/linq-go/commit/d91f1b1ac08165f8bc7fe15d4cb92676a1bbee45))

## [0.78.2](https://github.com/linq-team/linq-go/compare/v0.78.1...v0.78.2) (2026-12-01)


### Bug Fixes

* add device identification to message edit events ([72ca920](https://github.com/linq-team/linq-go/commit/72ca920407039916e9ba7595cdf1a787856ddb28))

## [0.78.1](https://github.com/linq-team/linq-go/compare/v0.78.0...v0.78.1) (2026-11-30)


### Bug Fixes

* clarify poll option creator and sender semantics ([4871dec](https://github.com/linq-team/linq-go/commit/4871decd5cf7ab44572f2501051de0bd854fd031))

## [0.78.0](https://github.com/linq-team/linq-go/compare/v0.77.5...v0.78.0) (2026-11-30)


### Features

* add device identification to webhooks for inbound messages and reactions ([ca73d2d](https://github.com/linq-team/linq-go/commit/ca73d2d41301f9acac4d2b2c41828b35d0d22537))

## [0.77.5](https://github.com/linq-team/linq-go/compare/v0.77.4...v0.77.5) (2026-11-24)


### Chores

* regenerate with updated release automation workflow ([61bd71d](https://github.com/linq-team/linq-go/commit/61bd71dfde76974c9217a3b864cca61f81b449cb))

## [0.77.4](https://github.com/linq-team/linq-go/compare/v0.77.3...v0.77.4) (2026-11-24)


### Chores

* update release automation for safer pr merging ([636ff65](https://github.com/linq-team/linq-go/commit/636ff651793d0b35231af929dea247e95830083a))

## [0.77.3](https://github.com/linq-team/linq-go/compare/v0.77.2...v0.77.3) (2026-11-23)


### Bug Fixes

* update phone reputation documentation links and descriptions ([73244fd](https://github.com/linq-team/linq-go/commit/73244fd54e941ed9a0e3cb72212033b019b49170))

## [0.77.2](https://github.com/linq-team/linq-go/compare/v0.77.1...v0.77.2) (2026-11-20)


### Bug Fixes

* clarify new conversation rate warning behavior ([2fd9e47](https://github.com/linq-team/linq-go/commit/2fd9e47f886081edcf396ea05316702ae32f1799))

## [0.77.1](https://github.com/linq-team/linq-go/compare/v0.77.0...v0.77.1) (2026-11-19)


### Bug Fixes

* update example in reputation driver label description ([1c3e750](https://github.com/linq-team/linq-go/commit/1c3e750d68976b1caf103b2ba1ef67c86a7f54b4))

## [0.77.0](https://github.com/linq-team/linq-go/compare/v0.76.1...v0.77.0) (2026-11-19)


### Features

* add text_decorations support to mention parts ([f3596bf](https://github.com/linq-team/linq-go/commit/f3596bf3a20f0836b5ead42ec17e439b6e32082c))

## [0.76.1](https://github.com/linq-team/linq-go/compare/v0.76.0...v0.76.1) (2026-11-19)


### Bug Fixes

* update reputation driver label example text ([49a645e](https://github.com/linq-team/linq-go/commit/49a645eb611578b17ab3aa0161a7917ae16290c0))

## [0.76.0](https://github.com/linq-team/linq-go/compare/v0.75.1...v0.76.0) (2026-11-19)


### Features

* add phone reputation state with reason codes ([599360c](https://github.com/linq-team/linq-go/commit/599360cfa5d11fa87c11a4a3df6a678e070cd031))

## [0.75.1](https://github.com/linq-team/linq-go/compare/v0.75.0...v0.75.1) (2026-11-19)


### Bug Fixes

* improve clarity in reputation driver descriptions ([ab81355](https://github.com/linq-team/linq-go/commit/ab81355c4339c532779ec2a0cb61207f4300a8f5))

## [0.75.0](https://github.com/linq-team/linq-go/compare/v0.74.0...v0.75.0) (2026-11-19)


### Features

* add label field to reputation driver details ([cc00676](https://github.com/linq-team/linq-go/commit/cc00676b9610ef61c12138482928e756c5b01abb))

## [0.74.0](https://github.com/linq-team/linq-go/compare/v0.73.1...v0.74.0) (2026-11-18)


### Features

* clarify imessage capability check behavior without from parameter ([fe47b2d](https://github.com/linq-team/linq-go/commit/fe47b2d0c961d3a2c3b7411e2b6e5d31826cd345))

## [0.73.1](https://github.com/linq-team/linq-go/compare/v0.73.0...v0.73.1) (2026-11-18)


### Bug Fixes

* clarify sms exclusion for send failure webhook event 4006 ([a338be9](https://github.com/linq-team/linq-go/commit/a338be9202ec0adce106cc674f01d55fa77dd059))

## [0.73.0](https://github.com/linq-team/linq-go/compare/v0.72.4...v0.73.0) (2026-11-16)


### Features

* add anchor parameter for sticker placement alignment ([0149daf](https://github.com/linq-team/linq-go/commit/0149daf2dca163d113561684cbc38b981dfb8013))

## [0.72.4](https://github.com/linq-team/linq-go/compare/v0.72.3...v0.72.4) (2026-11-13)


### Bug Fixes

* clarify messaging for flagged line delivery problems ([0126ddd](https://github.com/linq-team/linq-go/commit/0126ddde41754f017aa5848f3c32f68c3ee5dff8))

## [0.72.3](https://github.com/linq-team/linq-go/compare/v0.72.2...v0.72.3) (2026-11-10)


### Bug Fixes

* clarify message.failed webhook event ordering and delivery possibilities ([a464848](https://github.com/linq-team/linq-go/commit/a46484821eb04c46dd1541449b5b565290937569))

## [0.72.2](https://github.com/linq-team/linq-go/compare/v0.72.1...v0.72.2) (2026-11-09)


### Documentation

* clarify sticker placement coordinate system and behavior ([6b3c0d3](https://github.com/linq-team/linq-go/commit/6b3c0d36c4c7e59337840703d2af2d49ec890a2b))

## [0.72.1](https://github.com/linq-team/linq-go/compare/v0.72.0...v0.72.1) (2026-11-06)


### Documentation

* update sip configuration guidance in api documentation ([3e4b6d1](https://github.com/linq-team/linq-go/commit/3e4b6d1bc87b1241931b54d5ac39706a4a3b7e8f))

## [0.72.0](https://github.com/linq-team/linq-go/compare/v0.71.0...v0.72.0) (2026-11-06)


### Features

* support image tapbacks and improve reaction documentation ([277f0f9](https://github.com/linq-team/linq-go/commit/277f0f98dc5d71f675d99c01f011ab7db69f75aa))

## [0.71.0](https://github.com/linq-team/linq-go/compare/v0.70.0...v0.71.0) (2026-11-06)


### Features

* add force_notify option for imessage voice memos ([ec581d6](https://github.com/linq-team/linq-go/commit/ec581d687ad55a2c2ef05a7863b56b3018cd9fc4))

## [0.70.0](https://github.com/linq-team/linq-go/compare/v0.69.0...v0.70.0) (2026-10-09)


### Features

* add rate limit information and 429 responses to chat sharing and contact card endpoints ([4a7b498](https://github.com/linq-team/linq-go/commit/4a7b498ae7ce4c6d59fbbc3a0121c7d7df70be6a))

## [0.69.0](https://github.com/linq-team/linq-go/compare/v0.68.0...v0.69.0) (2026-10-08)


### Features

* add line_type field to handle and phone number resources ([f65f1ec](https://github.com/linq-team/linq-go/commit/f65f1ecd841ae44b7c726dade938a5a2cd4cb249))

## [0.68.0](https://github.com/linq-team/linq-go/compare/v0.67.1...v0.68.0) (2026-10-08)


### Features

* add type parameter to phone number resolution endpoint ([c9d8fa8](https://github.com/linq-team/linq-go/commit/c9d8fa835d720bd1afcd3c70aab34f103487de69))

## [0.67.1](https://github.com/linq-team/linq-go/compare/v0.67.0...v0.67.1) (2026-10-01)


### Bug Fixes

* clarify imessage app card update delivery requirements ([3923718](https://github.com/linq-team/linq-go/commit/39237180aaeb269902143455fb2ae19bf393406b))

## [0.67.0](https://github.com/linq-team/linq-go/compare/v0.66.0...v0.67.0) (2026-09-26)


### Features

* add token_prefix to api_token webhook events ([fbbe600](https://github.com/linq-team/linq-go/commit/fbbe60023bc61ce625c2e594a47237b3041651f4))

## [0.66.0](https://github.com/linq-team/linq-go/compare/v0.65.0...v0.66.0) (2026-09-26)


### Features

* add expires_at field to api token webhook events ([a9309d8](https://github.com/linq-team/linq-go/commit/a9309d83e0de36b7268813a9d8cf3a7f7658eb48))

## [0.65.0](https://github.com/linq-team/linq-go/compare/v0.64.1...v0.65.0) (2026-09-26)


### Features

* split contact card name into first and last name fields ([371a0de](https://github.com/linq-team/linq-go/commit/371a0de9f8a3fd997e2a9a6c5e92827d39de8940))

## [0.64.1](https://github.com/linq-team/linq-go/compare/v0.64.0...v0.64.1) (2026-09-26)


### Bug Fixes

* remove environment id field from webhook payloads ([fabd281](https://github.com/linq-team/linq-go/commit/fabd28110661b0c94ab8cb8d458efd4da199bea5))

## [0.64.0](https://github.com/linq-team/linq-go/compare/v0.63.2...v0.64.0) (2026-09-26)


### Features

* add webhook events for account changes ([76df70a](https://github.com/linq-team/linq-go/commit/76df70a40b025197c0a9b2f4b2c29baa1e775434))

## [0.63.2](https://github.com/linq-team/linq-go/compare/v0.63.1...v0.63.2) (2026-09-26)


### Bug Fixes

* update webhook retry behavior to 30-minute window with adjusted timing ([6e0b675](https://github.com/linq-team/linq-go/commit/6e0b67567d9623da988ef53ee03ac73471e27747))

## [0.63.1](https://github.com/linq-team/linq-go/compare/v0.63.0...v0.63.1) (2026-09-22)


### Bug Fixes

* clarify contact card requirement for sharing contact info ([a366616](https://github.com/linq-team/linq-go/commit/a3666161feea9b757db079b55b8d9c222631699f))

## [0.63.0](https://github.com/linq-team/linq-go/compare/v0.62.1...v0.63.0) (2026-09-20)


### Features

* add actor_handle to chat typing indicator events ([47fd3f2](https://github.com/linq-team/linq-go/commit/47fd3f2157e53d57444996d8ff8395bd03b81add))

## [0.62.1](https://github.com/linq-team/linq-go/compare/v0.62.0...v0.62.1) (2026-09-19)


### Bug Fixes

* update webhook header name examples to reflect current api ([d55b4ec](https://github.com/linq-team/linq-go/commit/d55b4ec63b7d9e28c38573b1b17589334d893c64))

## [0.62.0](https://github.com/linq-team/linq-go/compare/v0.61.1...v0.62.0) (2026-09-19)


### Features

* add delivery affinity routing headers to webhook subscriptions ([9bd608a](https://github.com/linq-team/linq-go/commit/9bd608ae1a3258ec5bb4e3a009ac0e08711e9ec7))

## [0.61.1](https://github.com/linq-team/linq-go/compare/v0.61.0...v0.61.1) (2026-09-16)


### Bug Fixes

* remove environment_id field from subscription objects ([3190ea3](https://github.com/linq-team/linq-go/commit/3190ea3b67437a33ab0e589fd1e8b6b52b501b9a))

## [0.61.0](https://github.com/linq-team/linq-go/compare/v0.60.0...v0.61.0) (2026-09-15)


### Features

* add inline stickers support for imessage text messages ([202f773](https://github.com/linq-team/linq-go/commit/202f77355e7ef00ab2607a2081130d584624d0c3))

## [0.60.0](https://github.com/linq-team/linq-go/compare/v0.59.0...v0.60.0) (2026-09-14)


### Features

* add phone_number.assigned and phone_number.released webhooks ([c0d19c3](https://github.com/linq-team/linq-go/commit/c0d19c3439253af7e798723236f7265155b3fb48))

## [0.59.0](https://github.com/linq-team/linq-go/compare/v0.58.0...v0.59.0) (2026-09-14)


### Features

* add environment_id field to subscription objects ([1cb4bcb](https://github.com/linq-team/linq-go/commit/1cb4bcb46fabca369bd6efc38e8cd8a14b9e166f))

## [0.58.0](https://github.com/linq-team/linq-go/compare/v0.57.2...v0.58.0) (2026-09-11)


### Features

* clarify sticker behavior for animated images and simplify docs ([71de955](https://github.com/linq-team/linq-go/commit/71de955984fe62615c886263462240a5b9726c36))

## [0.57.2](https://github.com/linq-team/linq-go/compare/v0.57.1...v0.57.2) (2026-09-11)


### Bug Fixes

* clarify location sharing stop endpoint behavior ([6f5776a](https://github.com/linq-team/linq-go/commit/6f5776a49e35d63a37df13a2cbccd6f6f696a524))

## [0.57.1](https://github.com/linq-team/linq-go/compare/v0.57.0...v0.57.1) (2026-09-10)


### Bug Fixes

* adjust sticker scale parameter bounds and defaults ([2605980](https://github.com/linq-team/linq-go/commit/2605980fa8b5e694ffdd9081d2a4a6b3e94eac46))

## [0.57.0](https://github.com/linq-team/linq-go/compare/v0.56.2...v0.57.0) (2026-09-10)


### Features

* add emoji sticker support alongside url and attachment_id ([d64158d](https://github.com/linq-team/linq-go/commit/d64158dd997469a3ad041709f7c7c8ab2e6001bb))

## [0.56.2](https://github.com/linq-team/linq-go/compare/v0.56.1...v0.56.2) (2026-09-10)


### Documentation

* clarify message service transport semantics ([6801c8a](https://github.com/linq-team/linq-go/commit/6801c8a1bd6c8e08f1df1821f3bdcd17820eadc2))

## [0.56.1](https://github.com/linq-team/linq-go/compare/v0.56.0...v0.56.1) (2026-09-09)


### Bug Fixes

* add 503 rate limit error responses to contact card endpoints ([c9161f1](https://github.com/linq-team/linq-go/commit/c9161f1735cd16cbcb57e932a29244d579923343))

## [0.56.0](https://github.com/linq-team/linq-go/compare/v0.55.0...v0.56.0) (2026-09-09)


### Features

* add stop location sharing endpoint for chats ([bdb60dd](https://github.com/linq-team/linq-go/commit/bdb60dd904a42ebc5f017831caee2152c15dd932))

## [0.55.0](https://github.com/linq-team/linq-go/compare/v0.54.0...v0.55.0) (2026-09-06)


### Features

* add app identity override for card updates on zero-day-retention lines ([b241eb4](https://github.com/linq-team/linq-go/commit/b241eb4a3fbd613f45a099a116e5fbece37f3def))

## [0.54.0](https://github.com/linq-team/linq-go/compare/v0.53.0...v0.54.0) (2026-09-06)


### Features

* add zero_retention field to message edited webhook ([5e2d11d](https://github.com/linq-team/linq-go/commit/5e2d11d158d5abc87a15435186fcc5458cc7fb5e))

## [0.53.0](https://github.com/linq-team/linq-go/compare/v0.52.0...v0.53.0) (2026-09-06)


### Features

* add zero_retention field to poll webhooks and update add options docs ([1b68c9d](https://github.com/linq-team/linq-go/commit/1b68c9d792a84f5f4061341fa933512ade770cad))

## [0.52.0](https://github.com/linq-team/linq-go/compare/v0.51.0...v0.52.0) (2026-09-05)


### Features

* add zero_retention field to message responses ([8654b71](https://github.com/linq-team/linq-go/commit/8654b7199d1f8a91e45ba0edda35495e413e1e1f))

## [0.51.0](https://github.com/linq-team/linq-go/compare/v0.50.0...v0.51.0) (2026-09-05)


### Features

* add sticker reactions and placement adjustment ([6c4ea0c](https://github.com/linq-team/linq-go/commit/6c4ea0cef2461c44d0ee02eed2ad0b606e6d28a6))

## [0.50.0](https://github.com/linq-team/linq-go/compare/v0.49.0...v0.50.0) (2026-09-04)


### Features

* expand app_clip part to support any registered app clip ([d9079f8](https://github.com/linq-team/linq-go/commit/d9079f8813142a8584bac701ed1b09874d915c2e))

## [0.49.0](https://github.com/linq-team/linq-go/compare/v0.48.2...v0.49.0) (2026-09-02)


### Features

* add webhook events for connections, location sharing, and payments ([3782540](https://github.com/linq-team/linq-go/commit/3782540b1801ad5e3e70c6c2ec59d76858072d5c))

## [0.48.2](https://github.com/linq-team/linq-go/compare/v0.48.1...v0.48.2) (2026-09-02)


### Bug Fixes

* clarify ephemeral message retention behavior and metadata handling ([979b7e4](https://github.com/linq-team/linq-go/commit/979b7e4c0d907a05d8d41089c1223f736b32f0f9))

## [0.48.1](https://github.com/linq-team/linq-go/compare/v0.48.0...v0.48.1) (2026-09-01)


### Bug Fixes

* clarify ephemeral message and attachment retention windows ([cc83cfe](https://github.com/linq-team/linq-go/commit/cc83cfe9de03162a9f637741982671a78ed9d22f))

## [0.48.0](https://github.com/linq-team/linq-go/compare/v0.47.0...v0.48.0) (2026-09-01)


### Features

* add metadata and merchant fields to payment handle response ([95d2199](https://github.com/linq-team/linq-go/commit/95d219997ca906bc6c0dcf368f7c9160b6dfa973))

## [0.47.0](https://github.com/linq-team/linq-go/compare/v0.46.1...v0.47.0) (2026-09-01)


### Features

* add contact card received webhook event ([a006393](https://github.com/linq-team/linq-go/commit/a00639390a0f719a69c59a4ad38fc40b0ea23d0a))

## [0.46.1](https://github.com/linq-team/linq-go/compare/v0.46.0...v0.46.1) (2026-09-01)


### Bug Fixes

* update documentation links to include imessage channel path ([19928de](https://github.com/linq-team/linq-go/commit/19928de194855dff0d753e081dd9fbf4fd49f972))

## [0.46.0](https://github.com/linq-team/linq-go/compare/v0.45.0...v0.46.0) (2026-09-01)


### Features

* add optional caption field to app clip card button ([bb8a6d9](https://github.com/linq-team/linq-go/commit/bb8a6d92823a45d24bedc846ad86f0e3ac2e9527))

## [0.45.0](https://github.com/linq-team/linq-go/compare/v0.44.1...v0.45.0) (2026-09-01)


### Features

* add mentions array to text parts, deprecate singular mention fields ([2613e6d](https://github.com/linq-team/linq-go/commit/2613e6d6949405660f495dd97b400e45aed3f1c3))

## [0.44.1](https://github.com/linq-team/linq-go/compare/v0.44.0...v0.44.1) (2026-08-31)


### Documentation

* clarify backstop behavior for ephemeral message storage ([07b7ad4](https://github.com/linq-team/linq-go/commit/07b7ad47ee6cff1d23c01573a0108bf7a1b4cf91))

## [0.44.0](https://github.com/linq-team/linq-go/compare/v0.43.1...v0.44.0) (2026-08-28)


### Features

* add discount support with coupons and promotion codes ([b0a5e7a](https://github.com/linq-team/linq-go/commit/b0a5e7a1f1de511d07d30e40ec0a0a61d21def46))

## [0.43.1](https://github.com/linq-team/linq-go/compare/v0.43.0...v0.43.1) (2026-08-28)


### Bug Fixes

* simplify mention fields in text parts, remove mentions array ([889fab7](https://github.com/linq-team/linq-go/commit/889fab776f8130a198ad5b52708749881bd22bb3))

## [0.43.0](https://github.com/linq-team/linq-go/compare/v0.42.0...v0.43.0) (2026-08-28)


### Features

* support multiple mentions per message part ([d0425d5](https://github.com/linq-team/linq-go/commit/d0425d5f9db4b5d40e84cd728cf27741c55fd7e4))


### Bug Fixes

* clarify reputation audit rate limiting and response behavior ([305b2e8](https://github.com/linq-team/linq-go/commit/305b2e80ace5332a872e16ee25364fd7805e0541))

## [0.42.0](https://github.com/linq-team/linq-go/compare/v0.41.0...v0.42.0) (2026-08-27)


### Features

* add Link wallet payment support ([d84ccd4](https://github.com/linq-team/linq-go/commit/d84ccd4a09ace7f921930f4ec4f588ec0d1e5f64))

## [0.41.0](https://github.com/linq-team/linq-go/compare/v0.40.0...v0.41.0) (2026-08-26)


### Features

* add chat.background_update_failed webhook event ([9b63518](https://github.com/linq-team/linq-go/commit/9b6351808e7377faff7726791d3c3be8d8684284))

## [0.40.0](https://github.com/linq-team/linq-go/compare/v0.39.0...v0.40.0) (2026-08-25)


### Features

* add contact_card.received webhook event ([34188c8](https://github.com/linq-team/linq-go/commit/34188c84aa25db44a0028de325cf5ac84fdf60b9))

## [0.39.0](https://github.com/linq-team/linq-go/compare/v0.38.3...v0.39.0) (2026-08-24)


### Features

* add location sharing webhook metadata and request validation ([9d7cfd4](https://github.com/linq-team/linq-go/commit/9d7cfd48da5c49de19c603bcdb4b7d089f19a36c))

## [0.38.3](https://github.com/linq-team/linq-go/compare/v0.38.2...v0.38.3) (2026-08-20)


### Documentation

* clarify transcript background field requirements and examples ([199da09](https://github.com/linq-team/linq-go/commit/199da0962549f2ba2b838d42d8d5f76a45021b9c))

## [0.38.2](https://github.com/linq-team/linq-go/compare/v0.38.1...v0.38.2) (2026-08-20)


### Bug Fixes

* clarify background color variant requirements and valid styles ([b88a6be](https://github.com/linq-team/linq-go/commit/b88a6be53e846036da2dd094cdde08d1324deffd))

## [0.38.1](https://github.com/linq-team/linq-go/compare/v0.38.0...v0.38.1) (2026-08-20)


### Documentation

* clarify experiences endpoint as authoritative api reference ([32bd0ef](https://github.com/linq-team/linq-go/commit/32bd0ef0085af92f2e8b1f477aba726027feaa3e))

## [0.38.0](https://github.com/linq-team/linq-go/compare/v0.37.0...v0.38.0) (2026-08-20)


### Features

* add mention and mention_range fields to message text parts ([7f1d5f6](https://github.com/linq-team/linq-go/commit/7f1d5f6cfcd9410296d5cf6170391a6fa339aa3d))

## [0.37.0](https://github.com/linq-team/linq-go/compare/v0.36.0...v0.37.0) (2026-08-20)


### Features

* clarify text decoration and mention behavior across recipient types ([1800852](https://github.com/linq-team/linq-go/commit/1800852976d8f2daa416155bf5d2152ae48de370))

## [0.36.0](https://github.com/linq-team/linq-go/compare/v0.35.0...v0.36.0) (2026-08-19)


### Features

* add apple pay app clip payment card support ([48e14c2](https://github.com/linq-team/linq-go/commit/48e14c2ef9cf48bc45d4e723062771e7b833f2f6))

## [0.35.0](https://github.com/linq-team/linq-go/compare/v0.34.2...v0.35.0) (2026-08-18)


### Features

* add chat.background_update_failed webhook event ([956759a](https://github.com/linq-team/linq-go/commit/956759ab7f897434aca81c82ce4592ec8383fa46))

## [0.34.2](https://github.com/linq-team/linq-go/compare/v0.34.1...v0.34.2) (2026-08-17)


### Bug Fixes

* clarify health check guidance for conversations and volume ([94018df](https://github.com/linq-team/linq-go/commit/94018df8f0d0f4aac7e659b748ab642a1559cfa0))

## [0.34.1](https://github.com/linq-team/linq-go/compare/v0.34.0...v0.34.1) (2026-08-17)


### Bug Fixes

* clarify poll webhook added_options field behavior ([0c9cf58](https://github.com/linq-team/linq-go/commit/0c9cf580a488c613de5614e350e886ad8cf11b10))

## [0.34.0](https://github.com/linq-team/linq-go/compare/v0.33.1...v0.34.0) (2026-08-14)


### Features

* add chat background and poll features ([8537c5e](https://github.com/linq-team/linq-go/commit/8537c5e35ed0b267fb861e5c131b49142dd14e5e))

## [0.33.1](https://github.com/linq-team/linq-go/compare/v0.33.0...v0.33.1) (2026-08-14)


### Bug Fixes

* clarify chat health status guidance and opt-out behavior ([b7bb8f1](https://github.com/linq-team/linq-go/commit/b7bb8f1043d715bdafc637c70b715860aff06607))

## [0.33.0](https://github.com/linq-team/linq-go/compare/v0.32.1...v0.33.0) (2026-08-14)


### Features

* add 403 error responses for ineligible phone numbers ([18968b0](https://github.com/linq-team/linq-go/commit/18968b076e832e276b83f4d2d16f8a5d60b9ab3d))

## [0.32.1](https://github.com/linq-team/linq-go/compare/v0.32.0...v0.32.1) (2026-08-13)


### Bug Fixes

* clarify address format requirements for messaging checks ([f8ba08d](https://github.com/linq-team/linq-go/commit/f8ba08d739abc5a97e595969e133e24c2bfccd7a))

## [0.32.0](https://github.com/linq-team/linq-go/compare/v0.31.1...v0.32.0) (2026-08-13)


### Features

* add detailed 503 errors and response fields for capability checks ([1e1eeef](https://github.com/linq-team/linq-go/commit/1e1eeef2b4ec35bfefcea76b861436f577b06e6c))

## [0.31.1](https://github.com/linq-team/linq-go/compare/v0.31.0...v0.31.1) (2026-08-12)


### Chores

* add auto-merge workflow for release prs ([173ceff](https://github.com/linq-team/linq-go/commit/173ceff52b075889c86c5ea0fd827153343b4b1d))


### Documentation

* add parameter descriptions for phone number audit endpoints ([173ceff](https://github.com/linq-team/linq-go/commit/173ceff52b075889c86c5ea0fd827153343b4b1d))

## [0.31.0](https://github.com/linq-team/linq-go/compare/v0.30.0...v0.31.0) (2026-08-12)


### Features

* add experiences api for native imessage cards ([a451335](https://github.com/linq-team/linq-go/commit/a4513357b7197f22f38d9dcd4c838fd0e1f71e90))
* add line reputation audit endpoints and report types ([a451335](https://github.com/linq-team/linq-go/commit/a4513357b7197f22f38d9dcd4c838fd0e1f71e90))
* rename agentkit to experience in card api ([a451335](https://github.com/linq-team/linq-go/commit/a4513357b7197f22f38d9dcd4c838fd0e1f71e90))


### Bug Fixes

* add example responses and parameter descriptions to experiences endpoints ([a451335](https://github.com/linq-team/linq-go/commit/a4513357b7197f22f38d9dcd4c838fd0e1f71e90))
* clarify api endpoints in documentation examples ([a451335](https://github.com/linq-team/linq-go/commit/a4513357b7197f22f38d9dcd4c838fd0e1f71e90))

## [0.30.0](https://github.com/linq-team/linq-go/compare/v0.29.1...v0.30.0) (2026-08-10)


### Features

* add blocked handles api for managing inbound message filtering ([c554139](https://github.com/linq-team/linq-go/commit/c554139366c7cfd7257a65fe410b54e97aabcf5b))
* add diagnostic fields to message failure webhook events ([c554139](https://github.com/linq-team/linq-go/commit/c554139366c7cfd7257a65fe410b54e97aabcf5b))
* regenerate SDKs from updated API spec ([c554139](https://github.com/linq-team/linq-go/commit/c554139366c7cfd7257a65fe410b54e97aabcf5b))


### Bug Fixes

* clarify opted-out status clearing behavior in chat health ([c554139](https://github.com/linq-team/linq-go/commit/c554139366c7cfd7257a65fe410b54e97aabcf5b))
* clarify stop keyword behavior and matching rules ([c554139](https://github.com/linq-team/linq-go/commit/c554139366c7cfd7257a65fe410b54e97aabcf5b))
* clarify stop keyword behavior for multi-chat replies ([c554139](https://github.com/linq-team/linq-go/commit/c554139366c7cfd7257a65fe410b54e97aabcf5b))
* expand webhook error code documentation for failure events ([c554139](https://github.com/linq-team/linq-go/commit/c554139366c7cfd7257a65fe410b54e97aabcf5b))


### Documentation

* clarify presigned url behavior and configuration ([c554139](https://github.com/linq-team/linq-go/commit/c554139366c7cfd7257a65fe410b54e97aabcf5b))

## [0.29.1](https://github.com/linq-team/linq-go/compare/v0.29.0...v0.29.1) (2026-08-04)


### Bug Fixes

* flatten poll subresources to avoid go compile errors ([ddf0603](https://github.com/linq-team/linq-go/commit/ddf0603d2e5e1a2fa4d1ff62a9b86970fbeeefe3))

## [0.29.0](https://github.com/linq-team/linq-go/compare/v0.28.0...v0.29.0) (2026-08-04)


### Features

* add action field to message content for app experiences ([10be1a9](https://github.com/linq-team/linq-go/commit/10be1a9b39c06e9eba65c49be83c652bd19ab947))
* add agentcard payment provider api ([10be1a9](https://github.com/linq-team/linq-go/commit/10be1a9b39c06e9eba65c49be83c652bd19ab947))
* add exclude_from parameter to control line selection ([10be1a9](https://github.com/linq-team/linq-go/commit/10be1a9b39c06e9eba65c49be83c652bd19ab947))
* add reconciled_at field to message objects ([10be1a9](https://github.com/linq-team/linq-go/commit/10be1a9b39c06e9eba65c49be83c652bd19ab947))
* support url-type fields in message action parameters ([10be1a9](https://github.com/linq-team/linq-go/commit/10be1a9b39c06e9eba65c49be83c652bd19ab947))


### Bug Fixes

* clarify contact card creation and update behavior ([10be1a9](https://github.com/linq-team/linq-go/commit/10be1a9b39c06e9eba65c49be83c652bd19ab947))
* clarify idempotency key behavior with deleted messages ([10be1a9](https://github.com/linq-team/linq-go/commit/10be1a9b39c06e9eba65c49be83c652bd19ab947))
* clarify message.failed webhook delivery behavior ([10be1a9](https://github.com/linq-team/linq-go/commit/10be1a9b39c06e9eba65c49be83c652bd19ab947))
* clarify opt-out keyword matching requirements for chat health ([10be1a9](https://github.com/linq-team/linq-go/commit/10be1a9b39c06e9eba65c49be83c652bd19ab947))

## [0.28.0](https://github.com/linq-team/linq-go/compare/v0.27.0...v0.28.0) (2026-07-26)


### Features

* regenerate SDKs from updated API spec ([#54](https://github.com/linq-team/linq-go/issues/54)) ([665e91b](https://github.com/linq-team/linq-go/commit/665e91b975c68adb761730fb7bd2220880e1cf7a))

## [0.27.0](https://github.com/linq-team/linq-go/compare/v0.26.1...v0.27.0) (2026-07-26)


### Features

* regenerate SDKs from updated API spec ([#52](https://github.com/linq-team/linq-go/issues/52)) ([cd18494](https://github.com/linq-team/linq-go/commit/cd18494310644a5c58683615c69440fc04d9f82e))

## [0.26.1](https://github.com/linq-team/linq-go/compare/v0.26.0...v0.26.1) (2026-07-06)


### Documentation

* clarify phone line reputation status descriptions ([#50](https://github.com/linq-team/linq-go/issues/50)) ([5855d94](https://github.com/linq-team/linq-go/commit/5855d94a8925e32bf4de5abe3dac5e25b0928c3c))

## [0.26.0](https://github.com/linq-team/linq-go/compare/v0.25.0...v0.26.0) (2026-06-21)


### Features

* phone line reputation + group chat icon ([#48](https://github.com/linq-team/linq-go/issues/48)) ([e5339a6](https://github.com/linq-team/linq-go/commit/e5339a6887112b331232492db41d398b0871f411))

## [0.25.0](https://github.com/linq-team/linq-go/compare/v0.24.0...v0.25.0) (2026-06-10)


### Features

* regenerate SDKs from updated API spec ([#45](https://github.com/linq-team/linq-go/issues/45)) ([14e4a51](https://github.com/linq-team/linq-go/commit/14e4a51270ff7f9ebdc48b855354259001f64bfd))


### Bug Fixes

* **ci:** parse release PR number in shell, not fromJSON in env ([#42](https://github.com/linq-team/linq-go/issues/42)) ([20fef3b](https://github.com/linq-team/linq-go/commit/20fef3b2c94c6f9e969469a86a18d5a23afd2710))
