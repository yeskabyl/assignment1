## How to run

Requires Go 1.26 or newer.

```bash
git clone https://github.com/yeskabyl/assignment1.git
cd assignment1
go run .
```

Checks before submitting:

```bash
gofmt -l .      # prints nothing when all files are formatted
go vet ./...    # prints nothing when there are no problems
```

## Sample sessions

### Exercise 1 – Library
```
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
```

### Exercise 2 – Shapes
```
Rectangle  area: 12.00    perimeter: 14.00
Circle     area: 3.14     perimeter: 6.28
Square     area: 4.00     perimeter: 8.00
Triangle   area: 6.00     perimeter: 12.00
```

### Exercise 3 – Company
```
Error: employee with ID 2 already exists
[Full-time] ID: 1, Name: Aliya, Monthly salary: 450000.00
[Part-time] ID: 2, Name: Timur, Rate: 2500.00/h, Hours: 60.0, Pay: 150000.00
[Full-time] ID: 3, Name: Dana, Monthly salary: 520000.00
```

### Exercise 4 – Bank
```
> 1
Amount: 0
Error: amount must be greater than 0
> 1
Amount: 500
Deposited.
> 2
Amount: 800
Error: insufficient funds: balance is 500.00
> 4
1. Deposit      500.00   balance: 500.00
```
