# Phase 5: Proof of Concept

**Status:** Not Started
**Dependencies:** All previous phases
**Estimated Effort:** 2-3 hours
**Output:** Complete end-to-end validation with one real feature

## Objective

Prove the entire system works by implementing a generic "Email Notification Service" feature using the SSOT-driven workflow. This demonstrates:

1. Feature modeling in SSOT
2. Automatic task generation
3. Validation integration
4. State tracking without manual updates

## Test Feature: Email Notification Service

A simple, generic feature for sending email notifications on system events:

```
### Email Notification Service
**Location:** `pkg/notifications/` (Example)
**Responsibility:** Send email notifications when system events occur

**Requirements:**
- Listen for system events via event bus
- Format event data into email templates
- Send emails via SMTP
- Log delivery status
- Handle failures gracefully
```

## POC Implementation Steps

### Step 1: Model the Feature in SSOT

**Run:**

```bash
./bin/ssot add-feature \
  --name="Email Notification Service" \
  --type=feature \
  --spec='{"description":"Send email notifications on system events","priority":"medium","target_phase":"Q1 2026"}' \
  --constraints='["Must support SMTP and SendGrid","Maximum 100 emails per minute","Email templates must be configurable"]'
```

**This creates:**
- 1 artifact in SSOT (type=feature, state=pending)
- Artifact ID: `feature-email-notifications`

### Step 2: Define Requirements (EARS notation)

**Create:** `docs/requirements/email-notifications.md`

```markdown
# Email Notification Service Requirements

## FR-01: Event Listening
WHEN a system event occurs on the event bus, THE SYSTEM SHALL receive and process the event.

## FR-02: Template Rendering
WHEN an event is received, THE SYSTEM SHALL render the event data using the configured email template.

## FR-03: Email Delivery
WHEN a template is rendered, THE SYSTEM SHALL send the email via the configured SMTP provider.

## FR-04: Delivery Status
WHEN an email is sent, THE SYSTEM SHALL log the delivery status (success or failure) to the database.

## FR-05: Error Handling
IF email delivery fails, THEN THE SYSTEM SHALL retry up to 3 times with exponential backoff.

## NFR-01: Rate Limiting
THE SYSTEM SHALL not exceed 100 emails per minute to avoid provider rate limits.

## NFR-02: Latency
Email sending SHALL be asynchronous and not block the event handler.
```

**Register requirements:**

```bash
./bin/ssot add-artifact \
  --name="Email Notification Requirements" \
  --type=requirement \
  --location="docs/requirements/email-notifications.md" \
  --parent="feature-email-notifications" \
  --spec='{"requirements":["FR-01","FR-02","FR-03","FR-04","FR-05","NFR-01","NFR-02"]}'
```

### Step 3: Break Down Into Implementable Artifacts

**Create code artifacts:**

```bash
# 1. Event listener
./bin/ssot add-artifact \
  --name="EventListener" \
  --type=code \
  --location="pkg/notifications/listener.go" \
  --parent="feature-email-notifications" \
  --depends-on="requirement-email-notifications" \
  --spec='{"package":"notifications","type":"struct","methods":["Listen","HandleEvent"]}'

# 2. Email sender
./bin/ssot add-artifact \
  --name="EmailSender" \
  --type=code \
  --location="pkg/notifications/sender.go" \
  --parent="feature-email-notifications" \
  --depends-on="artifact-event-listener" \
  --spec='{"package":"notifications","type":"struct","methods":["SendEmail","RenderTemplate"]}'

# 3. Retry handler
./bin/ssot add-artifact \
  --name="RetryHandler" \
  --type=code \
  --location="pkg/notifications/retry.go" \
  --parent="feature-email-notifications" \
  --spec='{"package":"notifications","type":"struct","methods":["Retry","CalculateBackoff"]}'

# 4. Tests
./bin/ssot add-artifact \
  --name="EmailSenderTests" \
  --type=test \
  --location="pkg/notifications/sender_test.go" \
  --validates="artifact-email-sender" \
  --spec='{"test_cases":["TestSendEmail_Success","TestSendEmail_Retry","TestSendEmail_RateLimit"]}'
```

**At this point, SSOT contains:**
- 1 feature artifact (email-notifications)
- 1 requirement artifact (7 requirements)
- 3 code artifacts (listener, sender, retry)
- 1 test artifact

### Step 4: Generate First Task

**Run task generator:**

```bash
./bin/ssot generate-tasks --ssot-db=./ssot.db
```

**Expected output:**

```
Found 5 work items

✅ EventListener - Task generated: tasks/task-001.json
⏸️  EmailSender - BLOCKED (waiting on: artifact-event-listener)
⏸️  RetryHandler - BLOCKED (waiting on: artifact-event-listener)
⏸️  EmailSenderTests - BLOCKED (waiting on: artifact-email-sender)
✅ Email Notification Requirements - Task generated: tasks/task-002.json

✅ Generated 2 tasks
```

**Inspect task:**

```bash
cat tasks/task-001.json
```

```json
{
  "type": "implement",
  "instructions": "# Implement: EventListener\n\n## Objective\nImplement the code artifact defined in the specification below.\n\n## Specification\n- package: notifications\n- type: struct\n- methods: Listen, HandleEvent\n\n## Dependencies (Already Completed)\n- Email Notification Requirements (requirement): docs/requirements/email-notifications.md\n\n## Constraints\n- Must support SMTP and SendGrid\n- Maximum 100 emails per minute\n- Email templates must be configurable\n\n## Related Tests\n(None defined yet)\n\n## Implementation Requirements\n1. Write production-quality Go code\n2. Follow project conventions and patterns\n3. Ensure type safety and error handling\n4. Write inline documentation for public APIs\n5. Keep functions small and focused\n",
  "acceptance_criteria": [
    "Code compiles without errors",
    "All existing tests still pass",
    "New code passes type validation (ODD)",
    "Code follows project conventions",
    "Public functions have documentation"
  ],
  "validation_steps": [
    "go build ./...",
    "go test ./...",
    "ssot validate artifact-event-listener"
  ]
}
```

### Step 5: Implement First Artifact

**Create:** `pkg/notifications/listener.go`

```go
package notifications

import (
    "context"
    "encoding/json"
    "log"
)

// EventListener listens for system events and triggers email notifications
type EventListener struct {
    eventBus chan []byte
    sender   *EmailSender
}

// NewEventListener creates a new event listener
func NewEventListener(sender *EmailSender) *EventListener {
    return &EventListener{
        eventBus: make(chan []byte, 100),
        sender:   sender,
    }
}

// SystemEvent represents a generic system event
type SystemEvent struct {
    Type      string                 `json:"type"`
    Timestamp string                 `json:"timestamp"`
    Severity  string                 `json:"severity"`
    Data      map[string]interface{} `json:"data"`
}

// Listen starts listening for events on the event bus
func (el *EventListener) Listen(ctx context.Context) error {
    log.Println("EventListener: Started listening for events")

    for {
        select {
        case <-ctx.Done():
            log.Println("EventListener: Shutting down")
            return ctx.Err()
        case eventData := <-el.eventBus:
            if err := el.HandleEvent(ctx, eventData); err != nil {
                log.Printf("EventListener: Error handling event: %v", err)
            }
        }
    }
}

// HandleEvent processes a single event
func (el *EventListener) HandleEvent(ctx context.Context, eventData []byte) error {
    var event SystemEvent
    if err := json.Unmarshal(eventData, &event); err != nil {
        return err
    }

    log.Printf("EventListener: Received event: type=%s, severity=%s", event.Type, event.Severity)

    // Determine if this event should trigger an email
    if el.shouldSendEmail(event) {
        return el.sender.SendEmail(ctx, event)
    }

    return nil
}

// shouldSendEmail determines if an event warrants an email notification
func (el *EventListener) shouldSendEmail(event SystemEvent) bool {
    // Simple logic: send email for high-severity events
    return event.Severity == "high" || event.Severity == "critical"
}

// PublishEvent publishes an event to the event bus (for testing)
func (el *EventListener) PublishEvent(event SystemEvent) error {
    data, err := json.Marshal(event)
    if err != nil {
        return err
    }

    el.eventBus <- data
    return nil
}
```

### Step 6: Run Validations

**Execute:**

```bash
# Build
go build ./pkg/notifications/

# Type validation
./bin/ssot validate artifact-event-listener

# Validate artifact exists and compiles
go test -c ./pkg/notifications/
```

**Expected SSOT updates:**
- Validation logged: `TypeValidator` → PASS
- Validation logged: `CompileValidator` → PASS
- Artifact state: `pending` → `in_progress` (on first validation)

### Step 7: Complete the Task

**Mark task complete:**

```bash
./bin/ssot complete-task task-001 \
  --result='{"files_created":["pkg/notifications/listener.go"],"lines_of_code":75,"validation_passes":2}'
```

**Expected SSOT updates:**
- Task status: `pending` → `completed`
- Artifact state: `in_progress` → `completed`
- State transition logged with reason: "Agent task completed"

### Step 8: Verify Next Task Generation

**Run generator again:**

```bash
./bin/ssot generate-tasks --ssot-db=./ssot.db
```

**Expected output:**

```
Found 4 work items

✅ EmailSender - Task generated: tasks/task-003.json
✅ RetryHandler - Task generated: tasks/task-004.json
✅ EmailSenderTests - Task generated: tasks/task-005.json

✅ Generated 3 tasks
```

**Note:** Tasks are now unblocked because dependency (`EventListener`) is completed!

### Step 9: Query Roadmap

**Query SSOT for feature status:**

```bash
./bin/ssot query --feature=feature-email-notifications --format=roadmap
```

**Expected output:**

```markdown
# Feature: Email Notification Service

**Status:** In Progress (25% complete)
**Priority:** Medium
**Target:** Q1 2026

## Requirements
✅ Email Notification Requirements (7 requirements defined)

## Implementation Progress
✅ EventListener - COMPLETED
   - Validated by: TypeValidator (PASS), CompileValidator (PASS)
   - Last updated: 2026-01-11 15:32:10

⏳ EmailSender - PENDING
   - Depends on: EventListener (completed)
   - Task generated: task-003.json

⏳ RetryHandler - PENDING
   - Depends on: EventListener (completed)
   - Task generated: task-004.json

## Tests
⏳ EmailSenderTests - PENDING
   - Validates: EmailSender
   - Task generated: task-005.json

## Next Actions
1. Implement EmailSender (task-003.json)
2. Implement RetryHandler (task-004.json)
3. Write tests (task-005.json)
```

## Validation Criteria

### ✅ POC Succeeds When:

1. **Feature Modeled:**
   - Feature exists in SSOT with all artifacts
   - Relationships are defined
   - Dependencies are tracked

2. **Tasks Auto-Generated:**
   - Query SSOT → Get list of actionable tasks
   - Tasks have minimal context (not entire codebase)
   - Acceptance criteria are clear

3. **Validations Auto-Logged:**
   - Run type validation → Result logged to SSOT
   - Artifact state updates automatically
   - No manual documentation updates needed

4. **Roadmap is Accurate:**
   - Query SSOT for feature status → Get accurate progress
   - Validation history is tracked
   - State transitions are audited

5. **Agent Workflow Works:**
   - Agent receives task with context
   - Agent implements code
   - Agent triggers validations
   - SSOT updates automatically
   - Next tasks become available

## Testing the Full Loop

**Script:** `scripts/test-poc.sh`

```bash
#!/bin/bash
set -e

echo "=== POC Test: Email Notification Service ==="

# Setup
echo "1. Initializing SSOT..."
./bin/ssot init --db=poc.db

# Model feature
echo "2. Modeling feature..."
./bin/ssot add-feature --name="Email Notification Service" \
  --spec='{"priority":"medium"}'

# Add artifacts
echo "3. Adding artifacts..."
./bin/ssot add-artifact --name="EventListener" \
  --type=code --location="pkg/notifications/listener.go"

# Generate task
echo "4. Generating tasks..."
./bin/ssot generate-tasks --ssot-db=poc.db

# Validate task exists
test -f tasks/task-001.json || (echo "❌ Task not generated"; exit 1)
echo "✅ Task generated"

# Simulate implementation
echo "5. Simulating implementation..."
mkdir -p pkg/notifications
cat > pkg/notifications/listener.go << 'EOF'
package notifications

type EventListener struct{}

func (el *EventListener) Listen() error {
    return nil
}
EOF

# Run validation
echo "6. Running validation..."
go build ./pkg/notifications/
./bin/ssot validate artifact-event-listener --ssot-db=poc.db

# Complete task
echo "7. Completing task..."
./bin/ssot complete-task task-001 --ssot-db=poc.db

# Query roadmap
echo "8. Querying roadmap..."
./bin/ssot query --feature=feature-email-notifications --format=roadmap --ssot-db=poc.db

echo ""
echo "✅ POC PASSED - All steps completed successfully"
echo ""
echo "Key outcomes:"
echo "  - Feature modeled in SSOT"
echo "  - Task auto-generated with context"
echo "  - Validation auto-logged"
echo "  - Roadmap query shows accurate state"
echo "  - NO MANUAL DOCUMENTATION UPDATES NEEDED"
```

## Success Metrics

**Before POC:**
- Developer manually updates roadmap
- Validation results in log files
- Agent context is entire codebase
- Feature progress is guesswork

**After POC:**
- Roadmap query shows real-time accurate state
- Validations automatically logged to SSOT
- Agent receives minimal perfect-sized context
- Feature progress is deterministic

## Rollout Plan

Once POC succeeds:

1. **Week 1-2:** Extract OpenSpec core (Phase 1)
2. **Week 3-4:** Build SSOT schema and CRUD (Phase 2)
3. **Week 5-6:** Wire ODD/ODIN validators (Phase 3)
4. **Week 7-8:** Build agent task generator (Phase 4)
5. **Week 9:** Run POC validation (Phase 5)
6. **Week 10+:** Migrate real features to SSOT

## Risks & Mitigation

| Risk | Mitigation |
|------|------------|
| SSOT becomes bottleneck | Use SQLite WAL mode, optimize queries |
| Task generation too slow | Cache dependency graphs, use async generation |
| Context packages too large | Implement smart pruning, reference by ID not content |
| Validation spam | Rate limit validations, deduplicate results |
| SSOT schema changes often | Use JSON specs for flexibility, version migrations |

## Next Steps

After POC:
1. Validate with multiple features
2. Performance test with 100+ artifacts
3. Integrate with CI/CD pipelines
4. Build web UI for roadmap visualization
5. Add real-time updates (WebSocket)
6. Implement GitHub integration (auto-create issues)

---

**Key Insight:** The POC proves the philosophical goal: **documentation IS the database, and it's always accurate without manual updates.**
