# [2.8.0](https://github.com/ronati/terraform-provider-typesense/compare/v2.7.1...v2.8.0) (2026-12-07)


### Bug Fixes

* **api-key:** replace the key when value changes ([94fb4a3](https://github.com/ronati/terraform-provider-typesense/commit/94fb4a3f9e20097fc23d7d280a557ca1cccfe200))
* **collection:** force replacement when enable_nested_fields changes ([e384eb4](https://github.com/ronati/terraform-provider-typesense/commit/e384eb4c5a14f67287234972e562d0be0b5b8f03))
* **document:** remove keys dropped from the configuration ([a062452](https://github.com/ronati/terraform-provider-typesense/commit/a06245247f0d7aa212e4e057153e1f95d87a4b52))
* **provider:** detect missing resources by HTTP status ([1648e1f](https://github.com/ronati/terraform-provider-typesense/commit/1648e1fed871be16e8bb74c0020aa493d4ed1fd1))
* **synonym:** store empty root as null and support dotted IDs ([48702df](https://github.com/ronati/terraform-provider-typesense/commit/48702df171fc3110c1650efc18bca2a5ebca3aa7))


### Features

* **alias:** repoint alias in place when collection_name changes ([71656b0](https://github.com/ronati/terraform-provider-typesense/commit/71656b07d5ebee290540c1fded7d0b43464fc086))

## [2.7.1](https://github.com/ronati/terraform-provider-typesense/compare/v2.7.0...v2.7.1) (2026-12-04)


### Bug Fixes

* **deps:** update vulnerable Go modules ([3bd3582](https://github.com/ronati/terraform-provider-typesense/commit/3bd3582e7de782fc087d34de12da0a8d671393d6))

# [2.7.0](https://github.com/ronati/terraform-provider-typesense/compare/v2.6.0...v2.7.0) (2026-02-20)


### Features

* **collections:** add support for all embed model_config fields ([becac1f](https://github.com/ronati/terraform-provider-typesense/commit/becac1f74a7ba0ce750d2277fdb1c4b0ef7a410b))

# [2.6.0](https://github.com/ronati/terraform-provider-typesense/compare/v2.5.0...v2.6.0) (2025-12-23)


### Features

* allow specifying Typesense API key as resource argument ([c6f4842](https://github.com/ronati/terraform-provider-typesense/commit/c6f4842b9ad11cf2fb64bbb06c09b9d12a2005a0))

# [2.5.0](https://github.com/ronati/terraform-provider-typesense/compare/v2.4.0...v2.5.0) (2025-12-18)


### Bug Fixes

* add ImportStateVerifyIgnore for deletion_protection in existing tests ([2a5b043](https://github.com/ronati/terraform-provider-typesense/commit/2a5b043f54a9d31b5224e851a378431c47e79c77))


### Features

* add deletion_protection attribute to collection resource ([323e228](https://github.com/ronati/terraform-provider-typesense/commit/323e228d7ba76584c6e4a7a4c1a8612e87a40213))

# [2.4.0](https://github.com/ronati/terraform-provider-typesense/compare/v2.3.0...v2.4.0) (2025-12-15)


### Features

* add image embed support to collection resource ([9b89cc1](https://github.com/ronati/terraform-provider-typesense/commit/9b89cc107be7d3cf85a87112621bda27f4d394fa))

# [2.3.0](https://github.com/ronati/terraform-provider-typesense/compare/v2.2.0...v2.3.0) (2025-12-13)


### Features

* add num_dim support for vector fields in collection resource ([7363e6b](https://github.com/ronati/terraform-provider-typesense/commit/7363e6ba3a53e0ff3b6528a2e97709a582c0a7b2))

# [2.2.0](https://github.com/ronati/terraform-provider-typesense/compare/v2.1.0...v2.2.0) (2025-12-10)


### Features

* add tests for collection resource field defaults ([d65ee3f](https://github.com/ronati/terraform-provider-typesense/commit/d65ee3f323ff275935d654be1d47717844e5be4e))
* enhance field default handling and add ModifyPlan support ([47c535c](https://github.com/ronati/terraform-provider-typesense/commit/47c535cec6f9a3c65b1e84be394a2028bd09fae8))
* replace plan modifiers with default values ([7f42329](https://github.com/ronati/terraform-provider-typesense/commit/7f423294a044bc7212ecfa9724849e660cc1d48a))

# [2.1.0](https://github.com/ronati/terraform-provider-typesense/compare/v2.0.0...v2.1.0) (2025-12-10)


### Features

* added pr validation ([f42e9bb](https://github.com/ronati/terraform-provider-typesense/commit/f42e9bbe20486997d9dd12fe522b2315ea0f7a39))
* added test coverage report ([5c42c8c](https://github.com/ronati/terraform-provider-typesense/commit/5c42c8cf83f7128cce5b1c278c09b1f278694ae7))
* added test coverage report ([bced5e0](https://github.com/ronati/terraform-provider-typesense/commit/bced5e0dfb9eaa97f7a83cdba9e7ec0b350244e2))
* fix test ([43aea0d](https://github.com/ronati/terraform-provider-typesense/commit/43aea0de55de9b79b77e73556590eef0722c63ad))
* fixed tests ([86e509d](https://github.com/ronati/terraform-provider-typesense/commit/86e509d7514222426a0da5a1eb82d4f5b76a8db0))
* update tests ([344017f](https://github.com/ronati/terraform-provider-typesense/commit/344017f70b054666fedc52c60d41f1c1d7190866))
* update tests ([5ebf3f6](https://github.com/ronati/terraform-provider-typesense/commit/5ebf3f61e4d16ceb7cb15a20761aafb068b25fdb))

# [2.0.0](https://github.com/ronati/terraform-provider-typesense/compare/v1.8.0...v2.0.0) (2025-08-08)


* Merge pull request #69 from ronati/add-release ([119e4c6](https://github.com/ronati/terraform-provider-typesense/commit/119e4c6ccb6eab272932ec8234e40af41e09c715)), closes [#69](https://github.com/ronati/terraform-provider-typesense/issues/69)


### BREAKING CHANGES

* Updated typesense supported version

# [1.8.0](https://github.com/ronati/terraform-provider-typesense/compare/v1.7.1...v1.8.0) (2025-03-04)


### Bug Fixes

* **ci:** intall terraform ([59ab462](https://github.com/ronati/terraform-provider-typesense/commit/59ab4623d201c9a193e599e210d413aba377b4c6))


### Features

* **collections:** Supporting more schema parameters and field parameters ([#2](https://github.com/ronati/terraform-provider-typesense/issues/2)) ([f95c25a](https://github.com/ronati/terraform-provider-typesense/commit/f95c25aad2cf33152ad090a17e90b3d39cb7e57b))

## [1.7.1](https://github.com/ronati/terraform-provider-typesense/compare/v1.7.0...v1.7.1) (2024-09-10)


### Bug Fixes

* Upgrade node version ([969cb50](https://github.com/ronati/terraform-provider-typesense/commit/969cb5012c344aec179905862c6743131047735d))

# [1.7.0](https://github.com/ronati/terraform-provider-typesense/compare/v1.6.0...v1.7.0) (2024-04-01)


### Features

* Implemented alias resource ([16cfd8c](https://github.com/ronati/terraform-provider-typesense/commit/16cfd8cd4ce7a008ea2856f5ad6edc6f5cd51cff))

# [1.6.0](https://github.com/ronati/terraform-provider-typesense/compare/v1.5.0...v1.6.0) (2024-03-27)


### Features

* Increase timeouts ([78f47be](https://github.com/ronati/terraform-provider-typesense/commit/78f47be75fbed117668ed2d602f3aefa37a80450))

# [1.5.0](https://github.com/ronati/terraform-provider-typesense/compare/v1.4.0...v1.5.0) (2024-03-27)


### Features

* Fixed nested fields ([e9ca6e9](https://github.com/ronati/terraform-provider-typesense/commit/e9ca6e9793a123a663006e2d68351ed528ee18e0))

# [1.4.0](https://github.com/ronati/terraform-provider-typesense/compare/v1.3.0...v1.4.0) (2024-03-27)


### Features

* Fixed import for synonyms and objects ([6f32569](https://github.com/ronati/terraform-provider-typesense/commit/6f32569b14e119a84f86302681a33393a64f9d6a))

# [1.3.0](https://github.com/ronati/terraform-provider-typesense/compare/v1.2.0...v1.3.0) (2024-03-22)


### Features

* Created document resource ([c0b7ee7](https://github.com/ronati/terraform-provider-typesense/commit/c0b7ee7786b618f981c99dee830ce1a365e17089))
* Fixed document update reponse processing ([4929a77](https://github.com/ronati/terraform-provider-typesense/commit/4929a77c7709f42417819cfcb14b29c7b02bf3c5))

# [1.2.0](https://github.com/ronati/terraform-provider-typesense/compare/v1.1.0...v1.2.0) (2024-03-21)


### Features

* Created synonym resource ([d8768de](https://github.com/ronati/terraform-provider-typesense/commit/d8768de2bb260cf455a1df57fc2fd13f205da1d0))
* Fix error handling and added checks for empty string ([cf67835](https://github.com/ronati/terraform-provider-typesense/commit/cf67835b55322acbdc075d2ae63b75326027f659))

# [1.1.0](https://github.com/ronati/terraform-provider-typesense/compare/v1.0.8...v1.1.0) (2024-03-19)


### Features

* Added support for object type ([4f6294a](https://github.com/ronati/terraform-provider-typesense/commit/4f6294a1ab21b61753986a200ce2a131b9273929))

## [1.0.8](https://github.com/ronati/terraform-provider-typesense/compare/v1.0.7...v1.0.8) (2024-03-11)


### Bug Fixes

* **ci:** Test action condition ([ea83d94](https://github.com/ronati/terraform-provider-typesense/commit/ea83d9450933a7992fbc771f12ac06743baff52d))

## [1.0.7](https://github.com/ronati/terraform-provider-typesense/compare/v1.0.6...v1.0.7) (2024-03-11)


### Bug Fixes

* **ci:** Test commit format ([8b3da2b](https://github.com/ronati/terraform-provider-typesense/commit/8b3da2bfc6f6fe3b01feb9d8af437baff12ca585))

## [1.0.6](https://github.com/ronati/terraform-provider-typesense/compare/v1.0.5...v1.0.6) (2024-03-11)


### Bug Fixes

* **ci:** Returned message format ([10d26cd](https://github.com/ronati/terraform-provider-typesense/commit/10d26cdf94900a2673cda07825bc7013768bf928))

## [1.0.5](https://github.com/ronati/terraform-provider-typesense/compare/v1.0.4...v1.0.5) (2024-03-11)


### Bug Fixes

* **ci:** Revert release message changes ([b41e45e](https://github.com/ronati/terraform-provider-typesense/commit/b41e45e8d959b45dd53a719f7998be996c832cc7))

## [1.0.4](https://github.com/ronati/terraform-provider-typesense/compare/v1.0.3...v1.0.4) (2024-03-11)


### Bug Fixes

* **ci:** Fixed docs generation ([302b82d](https://github.com/ronati/terraform-provider-typesense/commit/302b82d0806a10012171735c1dfb97a705e1507d))
* **ci:** Updated script ([04a15b7](https://github.com/ronati/terraform-provider-typesense/commit/04a15b7324e79bf4f6e0a262932c26720be1a98b))

## [0.0.7](https://github.com/ronati/terraform-provider-typesense/compare/v0.0.6...v0.0.7) (2024-03-07)


### Bug Fixes

* **ci:** Removed comment ([58425de](https://github.com/ronati/terraform-provider-typesense/commit/58425de0dabe84699f4ebdd75a55a6d6de3827bb))

## [0.0.6-beta.1](https://github.com/ronati/terraform-provider-typesense/compare/v0.0.5...v0.0.6-beta.1) (2024-03-07)


### Bug Fixes

* **ci:** Fixed typo in release triggers ([97372f1](https://github.com/ronati/terraform-provider-typesense/commit/97372f12fce26609d1b8766a2627fffb0aeb40ee))

## [0.0.5-beta.2](https://github.com/ronati/terraform-provider-typesense/compare/v0.0.5-beta.1...v0.0.5-beta.2) (2024-03-07)


### Bug Fixes


* **ci:** Fixed typo in release triggers ([97372f1](https://github.com/ronati/terraform-provider-typesense/commit/97372f12fce26609d1b8766a2627fffb0aeb40ee))

## [0.0.5-beta.1](https://github.com/ronati/terraform-provider-typesense/compare/v0.0.4...v0.0.5-beta.1) (2024-03-07)


### Bug Fixes

* **ci:** Added app token to checkout step ([33709af](https://github.com/ronati/terraform-provider-typesense/commit/33709af4f752396b14411f5bbbc9f3dc93a88039))
* **ci:** Added missed  environment ([605ed47](https://github.com/ronati/terraform-provider-typesense/commit/605ed47cf73fa5ed2d5e2387050ff095c49a0c86))
* **ci:** Fixed build logic ([5a37489](https://github.com/ronati/terraform-provider-typesense/commit/5a3748959cb034b536e031ec8417a98a877121ec))
* **ci:** Test app token to publish release to fixed branch ([f98510e](https://github.com/ronati/terraform-provider-typesense/commit/f98510eaf9c790987e3f475219862b6433b401f9))
* **ci:** Test write permissions to fix branch restriction ([51a4b28](https://github.com/ronati/terraform-provider-typesense/commit/51a4b28fe745509c860df7026b3839f4754a6e98))

## [0.0.2-test-build.3](https://github.com/ronati/terraform-provider-typesense/compare/v0.0.2-test-build.2...v0.0.2-test-build.3) (2024-03-04)


### Bug Fixes

* **tag fix:** Updated tag to test release ([c5a908b](https://github.com/ronati/terraform-provider-typesense/commit/c5a908b9308c04f820f05b16b3f5c5c1ed6882d2))
* **test:** test version build ([3a11093](https://github.com/ronati/terraform-provider-typesense/commit/3a11093c96e544fa8b5361414e02ac9066c83e21))

## [0.0.2-test-build.2](https://github.com/ronati/terraform-provider-typesense/compare/v0.0.2-test-build.1...v0.0.2-test-build.2) (2024-03-04)


### Bug Fixes

* **build:** comment commits check ([5f53d50](https://github.com/ronati/terraform-provider-typesense/commit/5f53d50b20bb8a41bf0dc3dd59e808d5201cd6e5))
* Returned commits check ([0b18c59](https://github.com/ronati/terraform-provider-typesense/commit/0b18c59b8b59391005c8f6d850699ec0fdc475c3))

## [0.0.2-test-build.1](https://github.com/ronati/terraform-provider-typesense/compare/v0.0.1...v0.0.2-test-build.1) (2024-03-01)


### Bug Fixes

* Disable commit check ([a1571ea](https://github.com/ronati/terraform-provider-typesense/commit/a1571ea50ccb343e9b4ca180c4a31ab84b2fbdfb))
* Fixed readme ([76322b4](https://github.com/ronati/terraform-provider-typesense/commit/76322b49524c46fa0d253f5861f63f31294bbf19))
