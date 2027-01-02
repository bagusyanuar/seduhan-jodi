# shellcheck shell=bash
# High-risk area of a file, where subtle bugs need the stronger reviewer model (empty when none).
# Sourced by scripts/review-scope.sh and scripts/review-carry.sh.
risk_of() {
  case "$1" in
    *.md) ;;
    */migrations/*|migrations/*) echo "migrations" ;;
    packages/go-core/platform/*) echo "platform (outbox, events, transactions, docnumber)" ;;
    */modules/inventory/*|*/modules/procurement/*|*/modules/distribution/*|*/modules/finance/*) echo "stock, documents, ledger" ;;
    */modules/org/*) echo "auth, permissions, outlet scoping" ;;
    *money*|*pricing*|*tax*|*rounding*|*uom*|*conversion*) echo "money or quantity math" ;;
    *powersync*|*sync*|*upload*|*offline*) echo "offline sync and upload idempotency" ;;
    *auth*|*rbac*|*permission*|*middleware*|*jwt*|*session*) echo "auth, permissions, outlet scoping" ;;
  esac
}
