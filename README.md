# League Standings Calculator

Go CLI to compute football league standings using 1974/75 English First Division rules:

- Win = 2 points, Draw = 1 point, Loss = 0 points
- Tiebreakers: Points, Goal Average (`goals_for / goals_against`), Goals Scored
- Matchweek cutoff: first `N` matches per team from date-sorted input

## Run

```bash
go run . -season 1974 -division 1 -weeks 10 england.csv
```

## Build

```bash
go build -o standings .
```

You can also pipe input via stdin:

```bash
cat england.csv | go run . -season 1974 -division 1 -weeks 10
```

## Test

```bash
go test ./...
```


