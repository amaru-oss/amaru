# Amaru Ecosystem Architecture

Status: **accepted architecture baseline and service-isolated planning package**. This package extends [#535](https://github.com/amaru-oss/amaru/issues/535). Accepted ADRs define target boundaries; the service milestone plan defines implementation sequencing. It does not authorize implementation outside those gates.

## Documents
1. [Legacy Architecture Assessment](LEGACY_ARCHITECTURE_ASSESSMENT.md)
2. [Target Ecosystem Architecture](ECOSYSTEM_TARGET_ARCHITECTURE.md)
3. [Legacy Capability Mapping](LEGACY_CAPABILITY_MAPPING.md)
4. [ADR Reconciliation](ADR_RECONCILIATION.md)
5. [Migration Roadmap](MIGRATION_ROADMAP.md)
6. [Cross-Product Contract Boundary Catalog](CONTRACT_BOUNDARY_CATALOG.md)
7. [Cross-Product Contract Envelope Design](CROSS_PRODUCT_CONTRACT_DESIGN.md)
8. [Implementation Readiness and Phased Execution Plan](IMPLEMENTATION_READINESS.md)\n9. [Service-Isolated Implementation Milestones](SERVICE_IMPLEMENTATION_MILESTONES.md)

## Status vocabulary
- **Observed**: directly supported by repository documentation, issue content or inspected structure.
- **Proposed**: target direction recommended for review; not an accepted ADR.
- **Open**: requires a product-owner decision or technical spike.
- **Not validated**: inspected evidence does not support a stronger claim.

## Review rules
- Existing ADRs remain authoritative until superseding or amending ADRs are accepted.
- Existing issues remain in place until scope and dependencies are reviewed.
- No Go code is mechanically ported into Rust.
- Product boundaries express responsibility and authority, not a mandate for microservices or immediate repository extraction.
