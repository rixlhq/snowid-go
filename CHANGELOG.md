# Changelog

SnowID Go is a high-performance, distributed-ready Snowflake ID generator for Go. It generates 64-bit, time-sorted, unique identifiers with zero allocations and thread-safe implementation.

## [1.1.2](https://github.com/rixlhq/snowid-go/compare/v1.1.1...v1.1.2) (2026-12-23)


### Bug Fixes

* **readme:** move translations to docs/translations ([d71934f](https://github.com/rixlhq/snowid-go/commit/d71934ffbe625a728d96ae4998c5f314f72267af))

## [1.1.1](https://github.com/rixlhq/snowid-go/compare/v1.1.0...v1.1.1) (2026-12-23)


### Bug Fixes

* **readme:** add Brazilian Portuguese translation ([bae5645](https://github.com/rixlhq/snowid-go/commit/bae564568b7f12710175116b87fd3e55bd4a02e4))
* **readme:** add French translation ([b310ec0](https://github.com/rixlhq/snowid-go/commit/b310ec0bfdb191ac2b8bc93d2f1f28a6d59f9c97))
* **readme:** add German translation ([60931e3](https://github.com/rixlhq/snowid-go/commit/60931e39cfab960a0fa9e8d95af4c725d82176e8))
* **readme:** add Indonesian translation ([d6928d3](https://github.com/rixlhq/snowid-go/commit/d6928d373267049cccb574464e847e612d09b9e4))
* **readme:** add Japanese translation ([ae9bd9f](https://github.com/rixlhq/snowid-go/commit/ae9bd9f26da11e5b261d34773395abe0a1bbee90))
* **readme:** add Korean translation ([6cbf3e0](https://github.com/rixlhq/snowid-go/commit/6cbf3e0d0448ebb0eae6e763efdd02ba06fa6d26))
* **readme:** add Russian translation ([093f616](https://github.com/rixlhq/snowid-go/commit/093f6169443349982c12a9ef5426f510382c4f7c))
* **readme:** add Simplified Chinese translation ([0e80606](https://github.com/rixlhq/snowid-go/commit/0e80606371f0302e9755223121ee2305a5cbc2c0))
* **readme:** add Spanish translation ([19de6fb](https://github.com/rixlhq/snowid-go/commit/19de6fb0a9ad21d4fb2806257da69a2d96407582))
* **readme:** add Turkish translation ([c410b39](https://github.com/rixlhq/snowid-go/commit/c410b393ca5fda5c95150b366b5b520930073181))

## [1.1.0](https://github.com/rixlhq/snowid-go/compare/v1.0.0...v1.1.0) (2026-12-23)


### Features

* **base62:** encode and decode IDs as Base62 ([115a1c1](https://github.com/rixlhq/snowid-go/commit/115a1c167d471c4487b65e5f9a5aecc60c841eab))
* **config:** set node bits and epoch with options ([43b7e4b](https://github.com/rixlhq/snowid-go/commit/43b7e4b995103c354b2ad5f78c2248441581bc07))
* **generator:** add TryGenerate and TryGenerateBatch ([c51d58b](https://github.com/rixlhq/snowid-go/commit/c51d58b186ad229672092a1b78c64d77f6ea078e))
* **generator:** generate IDs without a lock, a wait or an error ([0c7665e](https://github.com/rixlhq/snowid-go/commit/0c7665e045c2cf5a4712b942b65873df8063745e))
* **generator:** generate many IDs in one call with GenerateBatch ([5fec07d](https://github.com/rixlhq/snowid-go/commit/5fec07d67905297793635cc6364611b80a50dca4))
* **node:** say node ID instead of machine ID ([b27a4cc](https://github.com/rixlhq/snowid-go/commit/b27a4ccb23ce9491bc825bcd1cbb4c8ba8f77a56))


### Bug Fixes

* **docs:** rework README and correct behavior ([2dd9145](https://github.com/rixlhq/snowid-go/commit/2dd9145c0973df023f88bd4937234cb1fdfd4b20))
* rename module to github.com/rixlhq/snowid-go ([8a9c5c8](https://github.com/rixlhq/snowid-go/commit/8a9c5c8fb901da2a30b82ef19e8000aea1a41534))


### Performance Improvements

* **generator:** keep each node on its own cache lines ([b09338b](https://github.com/rixlhq/snowid-go/commit/b09338b168f2e0d80be561fc7f23d045e50c1b2b))

## 1.0.0 (2026-01-28)

### Features

- ❄️ **Initial Release**: Core implementation of Snowflake ID generation.
- ⚡️ **Performance**: High-performance implementation using atomic operations and minimizing allocations.
- 🔄 **Flexibility**: Support for custom epochs and machine IDs.
- 🌐 **Distributed**: Designed for distributed systems with 10-bit node ID support.
- 📈 **Improved Types**: Migrated ID type to `uint64` for better compatibility and range ([768da2f](https://github.com/rixlhq/snowid-go/commit/768da2fea9758212d86c3bafda2d4320d4810be8)).
- 🔒 **Concurrency**: Fully thread-safe implementation.
- 📚 **Documentation**: Added comprehensive README and examples.

### Bug Fixes

- 🛡️ **Race Conditions**: Resolved multiple race conditions in concurrent generation ([3f64f4a](https://github.com/rixlhq/snowid-go/commit/3f64f4a97e62fbe1c56a61e186551a4b3ec99786), [797db2d](https://github.com/rixlhq/snowid-go/commit/797db2d59afb358c29db2f34540608ff3be443a8)).
- 🎯 **Precision**: Fixed edge cases in timestamp and sequence handling.
- 🔄 **Stability**: Resolved infinite loop issues when using mock time and removed redundant UTC calls ([2dc837e](https://github.com/rixlhq/snowid-go/commit/2dc837edf840533e9cf6b39657829f08b37d346d)).
- 🔍 **Security**: Suppressed false positive integer overflow warnings ([26f06b0](https://github.com/rixlhq/snowid-go/commit/26f06b0a88c55e9c64cd5a1af7d664660ef5da50)).

### Chores & CI

- 🏗️ **Infrastructure**: Setup GitHub Actions for build, test, and release ([3a225d7](https://github.com/rixlhq/snowid-go/commit/3a225d7)).
- ✨ **Quality**: Implemented coverage reporting and linting ([cf969fb](https://github.com/rixlhq/snowid-go/commit/cf969fb)).
- 📦 **Dependencies**: Regular updates to Go version and GitHub Actions.
