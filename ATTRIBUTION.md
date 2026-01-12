# Attribution and Credits

## OpenSpec

This project builds upon the excellent work of the OpenSpec project:

**Repository:** https://github.com/openspec/openspec
**License:** [OpenSpec License - To Be Verified]
**Author(s):** OpenSpec Contributors

**What we use:**
- Task orchestration and graph algorithms (`pkg/orchestration/`)
- Topological sorting for dependency resolution (Kahn's algorithm)
- Task complexity modeling
- Dependency graph management

**Our improvements:**
- Generalized from API-specific to universal artifacts
- Added SSOT (Single Source of Truth) database layer
- Extended for AI agent task generation
- Added validation auto-logging integration
- Content-addressable caching for performance

**How to contribute back:**
We maintain a list of improvements in `UPSTREAM-CONTRIBUTIONS.md` that should be contributed back to OpenSpec once they are proven and tested.

## Outline-Driven Development (ODD)

Validation-first development patterns inspired by:

**Repository:** https://github.com/seattled23/outline-driven-development
**License:** [ODD License - To Be Verified]
**Author:** seattled23

**What we use:**
- Validation adapter patterns for integrating multiple validation tools
- Auto-logging validation results to SSOT
- State transition based on validation outcomes
- Artifact lifecycle management

**Our enhancements:**
- Generic validation interface supporting multiple validators
- Automatic artifact state updates based on validation results
- Validation history tracking and provenance

## Other Acknowledgments

- The Rust community for inspiration on ownership and lifecycle management
- The Go community for simplicity and pragmatism
- All future contributors to this project (see AUTHORS file when created)

## License Compatibility

This project is released under the MIT License to ensure maximum compatibility with upstream projects. We believe in open source and giving back to the community that has given us so much.

## Derivative Work Statement

AutoCode-Real is a derivative work that:
1. Extends OpenSpec's orchestration patterns for universal artifact management
2. Integrates ODD validation patterns for deterministic development workflows
3. Adds novel features (SSOT database layer, agent task generation)

All original contributions from AutoCode-Real are available under the MIT License and can be freely used, modified, and contributed back to upstream projects.

## Contact

For attribution questions or corrections, please open an issue at:
https://github.com/seattled23/autocode-real/issues

---

**Last Updated:** 2026-01-11
**Review Required:** Please verify upstream licenses before publication
