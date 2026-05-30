# Resume Prompts

Use these prompts to continue the Golang email-service learning project in future conversations.

## Continue From Current Progress

```text
I want to continue my Golang email-service learning project.

Project path:
current

Please read these files first:
- docs/superpowers/specs/2026-05-30-email-service-v1-design.md
- docs/superpowers/plans/2026-05-30-email-service-v1.md

Continue from the first unchecked task in the implementation plan. Teach me step by step before coding. For every new library, explain why we add it before using it. For every design pattern, explain what problem it solves in this project.

Follow the checklist in the markdown plan and update the checkboxes as tasks are completed. Run verification commands before marking any task done.
```

## Continue To Next Phase

```text
Phase 1 is done. I want to continue the Golang email-service project to the next phase.

Project path:
/Users/tienle/projects/golang/email-service

Please review:
- docs/superpowers/specs/2026-05-30-email-service-v1-design.md
- docs/superpowers/plans/2026-05-30-email-service-v1.md

First, verify Phase 1 is actually complete by checking the implementation plan, code, and test results. Then propose the next phase as a new markdown spec and implementation plan.

Keep the same learning style:
- make it runnable first, then improve it
- explain each library before adding it
- teach the design patterns used
- use PostgreSQL constraints where appropriate
- keep SMTP and Microsoft Graph as separate provider configurations
- update markdown checklists so progress can be resumed later
```
