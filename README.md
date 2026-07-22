# MoonWalk Kitchen Order System

A backend for a space-themed restaurant that estimates order completion time and keeps it accurate as the kitchen's workload changes.

## What it does

Set up a restaurant with chefs, equipment, and a menu. When an order is placed, the system checks current workload and returns a realistic completion time. As orders move through their lifecycle (received → preparing → ready → served), any order still waiting behind one that just finished gets recalculated automatically.

Two strategies, picked per restaurant:

- **simple_queue** - chefs as parallel workers, ignores equipment. Fast fallback.
- **resource_aware** - an order starts only once it has a free chef and every equipment type its dishes need. More accurate, so it only recalculates on real triggers (order placed, resource freed) - never on a plain countdown poll.

## How to run it

```bash
go mod tidy
go run ./cmd/server      # server on :8080, in-memory DB (resets on restart)
go test ./... -v         # run tests
```

## API

POST /restaurants
POST /restaurants/{id}/chefs
POST /restaurants/{id}/equipment
POST /restaurants/{id}/dishes
POST /restaurants/{id}/orders
GET /restaurants/{id}/orders
GET /restaurants/{id}/orders/{orderId}/countdown
PATCH /restaurants/{id}/orders/{orderId}/status
GET /restaurants/{id}/orders/{orderId}/logs

All JSON. `default_strategy` is `simple_queue` or `resource_aware`; blank/misspelled falls back to `simple_queue`.

## Structure

cmd/server -> wires everything up, starts the server
internal/models -> structs matching the database tables
internal/repository -> raw SQL, one file per table, no ORM
internal/strategy -> the two scheduling algorithms
internal/service -> validation, status transitions, reschedules
internal/handler -> HTTP handlers over the service layer

One-way flow: handler → service → repository/strategy.

## Design decisions

**Chefs get assigned even when busy.** `simple_queue` assigns new orders to whoever's free *soonest*, even mid-order. `assigned_chef_id` means "whose queue you're in," not "cooking right now."

**resource_aware approximates equipment reservations.** The `equipment` table only stores type and status, not which order held which unit. So the simulation assumes equipment stays tied up for an order until that order's existing ETA - not perfectly precise, but solid for a FIFO kitchen, and honest about the tradeoff.

**Status transitions are a fixed table, not inferred.** Allowed moves live in one map (`received → preparing/cancelled`, `preparing → ready/cancelled`, `ready → served`) so skip-aheads or backward moves can't slip through.

## Assumptions kept from the brief

- Each chef handles one order at a time; chefs are interchangeable.
- Equipment is a shared pool per type, released once prep time elapses.
- Strict FIFO per restaurant - no rush/priority orders.
- Recompute only on real triggers, never on a countdown poll.
- Single process, in-memory DB - no shared state across replicas.

## Edge cases handled

- Empty order items or unknown dish, clear error.
- Restaurant with no chefs/equipment, validation error, not a crash.
- Unknown/blank strategy name, falls back to `simple_queue`.
- Countdown after ETA has passed, clamped to zero.
- Cancelling an order releases its resources, same as finishing normally.
- Concurrent order placement can't grab the same chef/equipment, scheduling runs inside a single DB transaction.

## SOLID Principles

- **Single Responsibility** - each layer does one job: repository = SQL, strategy = scheduling math, service = business rules, handler = HTTP. Each repository file covers one table.
- **Open/Closed** - a new scheduling strategy can be added by implementing `Scheduler` and registering it, without touching existing strategies or the service layer.
- **Liskov Substitution** - `simple_queue` and `resource_aware` both implement `Scheduler`; the registry returns the interface, and callers use either one identically.
- **Interface Segregation** - `Scheduler` exposes only `Name()` and `Schedule()`; `Querier` exposes only `Query()` and `QueryRow()`. No unused methods forced on implementers.
- **Dependency Inversion** - the service layer depends on the `strategy.Scheduler` interface, not on `SimpleQueue` or `ResourceAware` directly, so swapping or adding strategies doesn't require service-layer changes.
