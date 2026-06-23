# math-skills

A simple Go program that reads a list of numbers from a file and calculates basic statistics.

## What it does

Given a file with one number per line, the program outputs:

- **Average** — sum of all numbers divided by count
- **Median** — middle value when sorted
- **Variance** — average of squared differences from the mean
- **Standard Deviation** — square root of variance

All results are rounded to the nearest integer.

## Usage

```bash
go run main.go data.txt
```

**data.txt** should look like this:
```
189
113
121
114
145
110
```

**Output:**
```
Average: 132
Median: 118
Variance: 785
Standard Deviation: 28
```

## Project structure

```
math-skills/
├── main.go          # entry point — reads the file, prints results
├── go.mod
└── stats/
    ├── reader.go    # reads the file line by line and parses numbers
    └── stats.go     # average, median, variance, standard deviation
```

## How to run

Make sure you have Go installed, then:

```bash

go run main.go data.txt
```