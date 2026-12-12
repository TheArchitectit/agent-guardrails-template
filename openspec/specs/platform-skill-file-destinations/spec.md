# platform-skill-file-destinations Specification

## Purpose

Defines target resolution for platform skill installers whose destination is a single rules file.

## Requirements

### Requirement: Single-file platform skills install at their declared file path
<!-- id: PLATFORM-SKILL-FILE-DESTINATIONS-01 -->

The platform skill installer SHALL write single-file rules directly to their declared destination rather than treating that destination as a directory.

#### Scenario: install Windsurf rules individually

- **WHEN** the user installs the `windsurf-rules` skill into a target root
- **THEN** the rules are written as a regular `.windsurfrules` file directly beneath that root

### Requirement: Directory-based destinations remain directories
<!-- id: PLATFORM-SKILL-FILE-DESTINATIONS-02 -->

The platform skill installer SHALL preserve directory-based destinations for skills declared with a destination directory.

#### Scenario: install a directory-based skill

- **WHEN** a skill declares a platform destination directory
- **THEN** its source file is placed within that directory using the platform's expected relative path

## Requirement Closure

| Requirement | Status | Implementation | Verification |
| --- | --- | --- | --- |
| `PLATFORM-SKILL-FILE-DESTINATIONS-01` (Single-file platform skills install at their declared file path) | **EXERCISED** | `scripts/setup_agents.py` | `tests/test_setup_agents.py` |
| `PLATFORM-SKILL-FILE-DESTINATIONS-02` (Directory-based destinations remain directories) | **EXERCISED** | `scripts/setup_agents.py` | `tests/test_setup_agents.py` |
