# Implementation Plans

This directory contains implementation plans for terraquote features and components. Plans serve as the source of truth for what work is in progress, what needs to be done, and what has been completed.

## Purpose

Implementation plans help with:
- **Breaking down complex features** into manageable tasks
- **Tracking progress** on ongoing work
- **Documenting decisions** made during implementation
- **Coordinating work** across multiple developers
- **Preserving context** for future maintenance

## Plan File Structure

Each plan should follow this template:

```markdown
# [Feature/Component Name]

**Status:** [Not Started | In Progress | Completed]
**Priority:** [High | Medium | Low]
**Assigned:** [Developer name or "Unassigned"]
**Started:** [Date]
**Completed:** [Date or "N/A"]

## Overview

Brief description of what this feature/component does and why it's needed.

## Context

Background information, related issues, design decisions, or architectural considerations.

## Dependencies

- List any other plans or components this depends on
- External dependencies (libraries, APIs, etc.)

## Tasks

Break down the implementation into concrete, actionable tasks:

- [ ] Task 1: Description
  - [ ] Subtask 1.1
  - [ ] Subtask 1.2
- [ ] Task 2: Description
- [x] Task 3: Completed task (with date: 2026-01-08)

## Implementation Notes

Document key decisions, challenges faced, and solutions found during implementation:

- **Decision:** Why approach X was chosen over Y
- **Challenge:** Problem encountered and how it was solved
- **Note:** Important implementation details

## Testing Requirements

- [ ] Unit tests for core functionality
- [ ] Integration tests for end-to-end flow
- [ ] Edge case handling
- [ ] Performance/benchmark tests (if applicable)
- [ ] Documentation updated

## Files Changed

List key files that were created or modified:
- `internal/parser/plan.go` - Terraform plan JSON parser
- `internal/parser/plan_test.go` - Test coverage
- `docs/guides/development/parser.md` - Developer documentation

## Related

- Issue: #123
- Related plans: `002-pricing-cache.md`
- Documentation: `docs/architecture/parser-architecture.md`
- Pull request: #456

## Success Criteria

How do we know this is done?
- [ ] All tasks completed
- [ ] Tests passing with >80% coverage
- [ ] Documentation updated
- [ ] Code reviewed and merged
- [ ] Feature works end-to-end

---

## Notes

Additional notes, follow-up work, or future improvements.
```

## Naming Convention

Use numbered prefixes for clear ordering:

```
001-project-setup.md
002-terraform-parser.md
003-pricing-cache.md
004-aws-ec2-handler.md
005-github-action.md
...
```

## File Organization

Plans can be organized into subdirectories as the project grows:

```
plans/
├── README.md              # This file
├── 001-project-setup.md
├── core/                  # Core functionality plans
│   ├── 002-terraform-parser.md
│   ├── 003-pricing-cache.md
│   └── 004-cost-calculator.md
├── handlers/              # Resource handler plans
│   ├── 010-aws-ec2.md
│   ├── 011-aws-rds.md
│   └── 020-azure-vm.md
└── integrations/          # CI/CD integration plans
    ├── 030-github-action.md
    └── 031-gitlab-ci.md
```

## Status Indicators

Use these standardized status labels:

- **Not Started**: Planning complete, ready to begin implementation
- **In Progress**: Currently being worked on
- **Blocked**: Waiting on dependencies or decisions
- **On Hold**: Deprioritized, may resume later
- **Completed**: Fully implemented, tested, and merged

## Workflow

### Creating a New Plan

1. Copy the template structure above
2. Fill in Overview, Context, and Tasks
3. Assign priority and owner
4. Commit to repository

### Working on a Plan

1. Update status to "In Progress"
2. Check off tasks as you complete them
3. Add implementation notes as you go
4. Update Files Changed section
5. Document any blockers or decisions

### Completing a Plan

1. Ensure all tasks are checked off
2. Verify all success criteria are met
3. Update status to "Completed"
4. Add completion date
5. Link to merged PRs

### Archiving

Completed plans remain in the directory as historical reference. Do not delete them.

## Current Plans

### Active (In Progress)
- Epic 2: CI/CD Integration (US-2.1 complete, US-2.2 and US-2.3 pending)
- Epic 5: Pricing Data Management (US-5.1 complete, US-5.2 and US-5.3 pending)

### Planned (Not Started)
- Epic 2: Remaining stories (US-2.2, US-2.3)
- Epic 5: Remaining stories (US-5.2, US-5.3)

### Completed
- Epic 1: Core Cost Estimation (US-1.1, US-1.2, US-1.3, US-1.4) - Completed 2025-01-11
- Epic 2: US-2.1 GitHub PR Comment - Completed 2025-01-11

## Quick Reference

**Start working on a feature?** → Check if a plan exists, if not, create one
**Update progress?** → Check off completed tasks, add implementation notes
**Feature complete?** → Update status, verify success criteria
**Need to add a task?** → Update the plan file, don't just comment in code
