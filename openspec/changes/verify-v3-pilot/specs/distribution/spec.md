## ADDED Requirements

### Requirement: Pilot validation records

Before recommending broad deployment, maintainers SHALL distinguish automated local evidence
from observed results on supported platforms, identity providers and release channels.

Guide `docs/RELEASE_CHECKLIST.md#before-broad-deployment` · Check `manual:docs/RELEASE_CHECKLIST.md#pilot-record`

#### Scenario: An external check has no evidence
- **WHEN** a release candidate passes local tests but a required pilot check is unverified
- **THEN** the check remains open and the candidate retains pilot status

#### Scenario: A trial fails
- **WHEN** the operator observes a failure on a target platform
- **THEN** the record identifies the affected build, observed outcome and rollback decision
