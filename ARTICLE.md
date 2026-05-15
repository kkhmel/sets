# Sets in Go: Finally, a Library That Feels Like It Belongs There

**TL;DR:** A new Go sets library that doesn't fight the language — it embraces it. Type alias instead of wrapper, stdlib-style API, zero dependencies, and ~30 functions that actually solve real problems.

---

## The Problem We've Been Ignoring

Here's a question that haunts every Go developer: _Why is there no Set in the standard library?_

The usual answer: "Just use `map[T]struct{}`!" And technically, that works. But let's be honest — after the hundredth time writing this:

```go
seen := make(map[string]struct{})
for _, item := range items {
    if _, exists := seen[item]; exists {
        continue
    }
    seen[item] = struct{}{}
    // ... do something 
}
```

You start to wonder: _Is this really the Go way? Or is it just Stockholm syndrome?_

The real problem isn't that Go lacks sets. It's that **every third-party set library feels like it was imported from another language**. Method chaining from JavaScript. Fluent APIs from Java. Generic containers that make you jump through hoops just to do basic operations.

What if there was a Set library that felt like it was **designed by the Go team**, not ported from somewhere else?

---

## Enter `github.com/kkhmel/sets`: Go Sets, Done Right

This library has one radical idea: **What if a Set library actually followed Go's design philosophy?**

### The Core Insight: Type Alias, Not Wrapper

Here's the genius move:

```go
type Set[E comparable] map[E]struct{}
```

That's it. A **type alias**, not a wrapper struct. This means:

✅ All native Go map operations work out of the box: `len()`, `clear()`, `delete()`, `for...range`
✅ Full access to the `maps` package from stdlib
✅ Zero runtime overhead — it IS a map
✅ No boxing, no unwrapping, no `.Iter()` gymnastics

```go
s := sets.From("apple", "banana", "cherry")

// Use it like a map, because it IS a map
count := len(s)                      // Native len()
clear(s)                             // Native clear()
sets.Delete(s, "apple", "banana")    // Delete multiple elements at once
for fruit := range s {               // Native range
    fmt.Println(fruit)
}
```

**This is the Go way.** Composable, transparent, idiomatic.

---

## Real-World Scenarios: Where This Library Shines

### Scenario 1: Data Pipeline — Functional Transformations

You're processing customer data for a marketing campaign.

```go
customers := sets.From(1001, 1002, 1003, 1004, 1005)

// Filter: Only active customers
activeCustomers := sets.Filter(customers, func(id int) bool {
    return customer.IsActive(id)
})

// Validate: Check if ALL customers are verified
if sets.Every(activeCustomers, customer.IsVerified) {
    fmt.Println("All customers verified - ready to send")
}

// Calculate: Total loyalty points
totalPoints := sets.Reduce(activeCustomers, 0, func(sum, id int) int {
    return sum + customer.GetPoints(id)
})
fmt.Printf("Total points: %d\n", totalPoints)

// Transform: Anonymize IDs for analytics export
anonymizedIDs := sets.Map(customers, func(id int) string {
    return fmt.Sprintf("CUST_%x", sha256.Sum256([]byte(fmt.Sprint(id))))[:8]
})
// {CUST_a3f2b1c4, CUST_d7e8f9a0, ...}
```

---

### Scenario 2: Batch Processing — Deduplication & Chunking

You're processing a CSV file with millions of user IDs, deduplicating them, and making API calls in batches.

```go
// Read user IDs from CSV (returns iter.Seq[int] with duplicates)
userIDStream := readUserIDsFromCSV("uploads/users.csv")

// Deduplicate using Collect
uniqueUsers := sets.Collect(userIDStream)

// Process in batches of 100 to avoid rate limits
for batch := range sets.Chunk(uniqueUsers, 100) {
    if err := api.UpdateUsers(ctx, batch); err != nil {
        return fmt.Errorf("batch update failed: %w", err)
    }
    time.Sleep(100 * time.Millisecond) // Rate limiting
}

fmt.Println("All users processed successfully")
```

---

### Scenario 3: Access Control — Predicates & Validation

You're implementing a role-based access control (RBAC) system with permission rules.

```go
// Define role permissions
adminPerms := sets.From("read", "write", "delete", "admin")
editorPerms := sets.From("read", "write", "delete")
viewerPerms := sets.From("read")

// User's actual permissions (from multiple roles)
userPerms := sets.Union(viewerPerms, editorPerms)

// Does user have ALL required permissions?
if sets.Subset(userPerms, requiredPerms) {
    fmt.Println("Access granted")
}

// Find permissions gap for upgrade path
missingPerms := sets.Difference(adminPerms, userPerms)
if len(missingPerms) > 0 {
    fmt.Printf("Upgrade to Admin would grant: %v\n", missingPerms)
}
```

---

## Why This Library Feels Different

### 1. **It Follows the Standard Library's Design**

The API mirrors `maps` and `slices` packages:

- Composable functions, not method chains
- Each function does one thing well
- Consistent naming conventions
- Variadic parameters where they make sense
- No fluent APIs or builders

```go
// Clean, functional style
result := sets.Intersection(
    sets.Union(set1, set2),
    sets.Difference(set3, set4),
)

// Not this object-oriented mess:
// result := set1.Union(set2).Intersection(set3.Difference(set4))
```

### 2. **Comprehensive Function Set**

~30 functions covering:

- **Set Theory**: Union, Intersection, Difference, SymmetricDifference, CartesianProduct
- **Predicates**: Contains, ContainsAll, ContainsAny, Some, Every, Equal, Overlaps, Subset, ProperSubset
- **Functional**: Map, Filter, Reduce
- **Mutation**: Insert, Delete, DeleteFunc, Replace, ReplaceFunc
- **Conversion**: FromSlice, FromSliceFunc, ToSlice, ToSliceFunc
- **Iterators**: All, InsertSeq, Collect, Chunk, InsertSeq

### 3. **Graceful nil Handling**

Just like `maps` and `slices`:

```go
var s sets.Set[string]  // nil set

len(s)                  // 0 (not a panic!)
sets.Contains(s, "x")   // false
sets.ToSlice(s)         // nil
sets.Clone(s)           // nil
```

Read-only operations handle nil gracefully. Write operations panic (same as map assignment to nil).

### 4. **Performance-First Design**

- **Zero-cost abstraction**: Direct use of Go's optimized map implementation
- **Smart pre-allocation**: Operations pre-allocate capacity based on input sizes to minimize reallocation
- **Zero-byte values**: `struct{}` as map value (0 bytes per element) for minimal memory footprint
- **Inlining-friendly**: Simple functions designed for compiler optimization

Time and space complexity documented for every function.

### 5. **Zero Dependencies**

Pure Go stdlib only. No supply chain risks, no version conflicts, no bloat.

---

## The API That Reads Like Prose

Here's the real test: can you read this code aloud and have it sound like natural English?

```go
// Data validation pipeline
if sets.Every(records, isValid) &&
   sets.Some(records, isPriority) &&
   !sets.ContainsAny(records, blacklistedIDs...) {

    processRecords(records)
}
```

**Read it aloud:**
_"If every record is valid, and some record is priority, and records don't contain any blacklisted IDs, then process records."_

That's **not code**, that's a **specification written in Go.**

More examples:

```go
// Service health check
if sets.Overlaps(failedServices, criticalServices) {
    triggerIncident("Critical service failure detected")
}
// "If failed services overlap with critical services..."

// User eligibility
if sets.ContainsAll(userPermissions, "write", "delete", "admin") &&
   !sets.Contains(bannedUsers, userID) {
    grantAccess()
}
// "If user permissions contain all of write, delete, and admin,
//  and user is not contained in banned users..."
```

**No mental translation. No cognitive load. Just plain English.**

---

## Quick Start

```bash
go get github.com/kkhmel/sets
```

Requires Go 1.23+ (for iterator support).

```go
package main

import (
    "fmt"
    "github.com/kkhmel/sets"
)

func main() {
    numbers := sets.From(1, 2, 3, 4, 5)

    // Use native operations
    fmt.Println(len(numbers))  // 5

    // Use library functions
    evens := sets.Filter(numbers, func(n int) bool { return n%2 == 0 })
    fmt.Println(evens)  // {2, 4}

    // Combine both
    clear(numbers)
    sets.Insert(numbers, 10, 20, 30)
    fmt.Println(numbers)  // {10, 20, 30}
}
```

---

## The Bottom Line

Most Go libraries try to **add** things to the language. This one tries to **complete** it.

If you've ever:

- Written `map[T]struct{}` and wished it had built-in set operations
- Struggled with verbose permission/tag logic
- Wanted functional operations without sacrificing readability
- Needed set theory in production code without external dependencies

**This library was built for you.**

It doesn't feel like a third-party library. It feels like **the package the Go team forgot to ship**.

---

## Links

- **GitHub**: [github.com/kkhmel/sets](https://github.com/kkhmel/sets)
- **Documentation**: [pkg.go.dev/github.com/kkhmel/sets](https://pkg.go.dev/github.com/kkhmel/sets)
- **License**: MIT

---

**Give it a try. You'll forget it's not in the standard library.**

```bash
go get github.com/kkhmel/sets
```
