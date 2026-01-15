#!/usr/bin/env bash

# OpenSpec Review Suite - Run all review agents
# Usage: ./review_all.sh [change-name] [agent]
# Examples:
#   ./review_all.sh add-project-scaffold          # Run all agents
#   ./review_all.sh add-project-scaffold gaps      # Run only Gap Analysis
#   ./review_all.sh add-project-scaffold coverage  # Run only Coverage Analysis

set -e

CHANGE_NAME="${1:-}"
AGENT="${2:-all}"

if [ -z "$CHANGE_NAME" ]; then
  echo "Usage: ./review_all.sh [change-name] [agent]"
  echo ""
  echo "Change names:"
  ls -d openspec/changes/*/ | xargs -n1 basename | grep -v archive
  echo ""
  echo "Agents: gaps, coverage, requirements, architecture, integration, all"
  exit 1
fi

CHANGE_PATH="openspec/changes/$CHANGE_NAME"

if [ ! -d "$CHANGE_PATH" ]; then
  echo "❌ Change not found: $CHANGE_PATH"
  exit 1
fi

echo "🔍 OpenSpec Review Suite for: $CHANGE_NAME"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

run_agent() {
  local agent_name=$1
  local agent_file="openspec/review-agents/${agent_name}-analysis.instructions.md"
  
  case "$agent_name" in
    gaps)
      agent_file="openspec/review-agents/gaps-analysis.instructions.md"
      echo ""
      echo "📋 Gap Analysis Agent"
      echo "────────────────────────────────────────────"
      echo "This agent identifies missing pieces in:"
      echo "  • Proposal completeness (Why, What, Impact, Risks, Next)"
      echo "  • Design completeness (Architecture, decisions, error handling)"
      echo "  • Specification completeness (EARS requirements, acceptance)"
      echo "  • Task completeness (Phase planning, CI/CD integration)"
      echo ""
      echo "To run in Copilot Chat:"
      echo "  1. Open: $agent_file"
      echo "  2. Reference: @gap-analysis-agent in chat"
      echo "  3. Ask: Analyze $CHANGE_PATH/"
      ;;
    coverage)
      agent_file="openspec/review-agents/capability-coverage.instructions.md"
      echo ""
      echo "📦 Capability Coverage Agent"
      echo "────────────────────────────────────────────"
      echo "This agent verifies all features have specs:"
      echo "  • Build feature inventory from proposal"
      echo "  • Check each feature has a spec or placeholder"
      echo "  • Identify missing capabilities"
      echo "  • Map dependency chain between features"
      echo ""
      echo "To run in Copilot Chat:"
      echo "  1. Open: $agent_file"
      echo "  2. Reference: @coverage-agent in chat"
      echo "  3. Ask: Check coverage for $CHANGE_PATH/"
      ;;
    requirements)
      agent_file="openspec/review-agents/requirements-completeness.instructions.md"
      echo ""
      echo "✅ Requirements Completeness Agent"
      echo "────────────────────────────────────────────"
      echo "This agent validates requirements quality:"
      echo "  • Verify EARS notation compliance"
      echo "  • Check requirements are testable"
      echo "  • Verify acceptance criteria coverage"
      echo "  • Identify testability gaps"
      echo ""
      echo "To run in Copilot Chat:"
      echo "  1. Open: $agent_file"
      echo "  2. Reference: @requirements-agent in chat"
      echo "  3. Ask: Analyze $CHANGE_PATH/specs/"
      ;;
    architecture)
      echo ""
      echo "🏗️ Architecture Validation Agent"
      echo "────────────────────────────────────────────"
      echo "Status: ⏳ COMING SOON"
      echo "This agent will validate:"
      echo "  • Design decisions support requirements"
      echo "  • Architecture accommodates identified needs"
      echo "  • System design is coherent and complete"
      return 1
      ;;
    integration)
      echo ""
      echo "🔗 Integration Points Agent"
      echo "────────────────────────────────────────────"
      echo "Status: ⏳ COMING SOON"
      echo "This agent will verify:"
      echo "  • All system integrations mapped"
      echo "  • External dependencies identified"
      echo "  • Integration contracts defined"
      return 1
      ;;
    *)
      echo "❌ Unknown agent: $agent_name"
      echo "Available agents: gaps, coverage, requirements, architecture, integration"
      return 1
      ;;
  esac
  
  if [ ! -f "$agent_file" ]; then
    echo "❌ Agent file not found: $agent_file"
    return 1
  fi
  
  echo ""
  echo "📄 Instruction file: $agent_file"
  echo ""
}

case "$AGENT" in
  gaps)
    run_agent gaps
    ;;
  coverage)
    run_agent coverage
    ;;
  requirements)
    run_agent requirements
    ;;
  architecture)
    run_agent architecture
    ;;
  integration)
    run_agent integration
    ;;
  all)
    echo ""
    echo "🚀 Running all agents sequentially..."
    echo ""
    run_agent gaps || echo "⚠️ Gap analysis skipped"
    run_agent coverage || echo "⚠️ Coverage analysis skipped"
    run_agent requirements || echo "⚠️ Requirements analysis skipped"
    run_agent architecture || echo "⚠️ Architecture validation skipped (coming soon)"
    run_agent integration || echo "⚠️ Integration validation skipped (coming soon)"
    
    echo ""
    echo "📊 Review Summary"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "✅ 3 agents ready to use: gaps, coverage, requirements"
    echo "⏳ 2 agents coming soon: architecture, integration"
    echo ""
    echo "Next: Open each agent file in Copilot Chat"
    echo "      Reference as @[agent-name] in your chat prompt"
    ;;
  *)
    echo "❌ Unknown agent: $AGENT"
    echo "Available: gaps, coverage, requirements, architecture, integration, all"
    exit 1
    ;;
esac

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "💡 To run these agents:"
echo "   1. Open the instruction file in VS Code"
echo "   2. Open Copilot Chat (@# button)"
echo "   3. Reference the agent by name (@agent-name)"
echo "   4. Provide the analysis prompt (see examples in file)"
echo ""
echo "Example Copilot Chat:"
echo '  @requirements-agent'
echo "  Analyze specs/drift/spec.md"
echo "  Check which requirements follow EARS notation"
echo "  and which are testable"
echo ""
