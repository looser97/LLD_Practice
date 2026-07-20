# Design an Expense Tracker (DSA + LLD Interview Problem)

## Overview

Design an **in-memory Expense Tracker** application similar to Splitwise. The application should support recording shared expenses, tracking balances between users, and generating spending analytics.

The goal is to build a clean, extensible design while choosing efficient data structures for the required operations.

---

# Functional Requirements

## 1. User Management

The system should support multiple users.

Each user has:

- `userId`
- `name`

Assume all users are created before any expense is recorded.

---

## 2. Expenses

Each expense contains:

- `expenseId`
- `paidBy`
- `amount`
- `description`
- `timestamp`
- `participants`

The application should support the following split types.

### Equal Split

Example:

- Alice pays ₹1200
- Participants: Alice, Bob, Charlie

Each participant owes ₹400.

---



### Exact Split

Example:

- Alice pays ₹1000

Distribution:

- Bob owes ₹300
- Charlie owes ₹700

---



### Percentage Split

Example:

- Alice pays ₹1000

Distribution:

- Bob owes 40%
- Charlie owes 60%

---



## 3. Balance Tracking

The application should continuously maintain balances between users.

Example:

- Bob owes Alice ₹300
- Charlie owes Alice ₹500

Balances should be updated immediately after every expense.

---



# Supported Operations

Implement the following APIs.

## Add Expense

```text
addExpense(...)
```

---



## Show Balance Between Two Users

```text
showBalance(alice, bob)
```

Example output:

```text
Bob owes Alice ₹250
```

---



## Show All Balances of a User

```text
showUserBalances(alice)
```

Example:

```text
Bob owes Alice ₹250
Charlie owes Alice ₹700
```

---



## Show Global Balances

```text
showAllBalances()
```

---



## Expense History

Return the expenses of a user ordered by timestamp.

```text
getExpenseHistory(userId)
```

---



## Analytics

Support the following queries:

### Top K Spenders

Users ranked by total amount paid.

```text
getTopKSpenders(k)
```

---



### Top K Borrowers

Users ranked by outstanding debt.

```text
getTopKBorrowers(k)
```

---



### Monthly Spending

Return spending grouped by month.

Example:

```text
March

Alice    5000
Bob      3200
```

---



# Constraints

- Users ≤ 100,000
- Expenses ≤ 1,000,000
- Queries ≤ 100,000

Aim for approximately the following complexities:


| Operation       | Target Complexity         |
| --------------- | ------------------------- |
| Add Expense     | O(number of participants) |
| Balance Lookup  | O(1)                      |
| Expense History | O(log n + k) or better    |
| Top K Queries   | O(k log n)                |


---



# Expectations

Your solution should demonstrate:

- Clean object-oriented design
- Extensible architecture
- Appropriate use of interfaces/abstractions
- Efficient data structures
- Good separation of responsibilities

---



# Follow-up Questions

Your design should be flexible enough to support future requirements such as:

1. Undo the last expense.
2. Edit an existing expense.
3. Delete an expense.
4. Delete a user (only if balances are settled).
5. Simplify debts to minimize the number of transactions.
6. Support recurring expenses.
7. Make the application thread-safe.
8. Persist data to a database.
9. Expose the functionality through REST APIs.
10. Handle expenses with thousands of participants efficiently.

---



# Notes

- Do not use floating-point values for money. Use integer paise/cents or another precise representation.
- Focus on correctness, clean design, and scalability.
- Assume the application runs in-memory unless persistence is explicitly added as a follow-up requirement.

