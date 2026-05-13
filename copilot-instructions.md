# Project: League Standings Calculator

## The Problem

We want you to create a production-ready, command-line application that will calculate the
league standing table for a football (soccer) league. Then use this code to calculate league
standings for the English First Division in the 10th week of the 1974/75 season. 
You do not need to be an expert in sports or football to complete this assignment, but you may need to do some research.

## The rules
- The rules for calculating league standings should follow those used by the English First Division in the season in question.
- Division used Goal Average (not Goal Difference) as the primary tiebreaker.
- Goal Average Formula: Goals For / Goals Against
- Points: 2 points for a win, 1 for a draw, 0 for a loss.
- Tiebreaker Order: 1) Points, 2) Goal Average, 3) Goals Scored.

## Data 
- england.csv contains the match data
- The csv header is: "Date","Season","home","visitor","FT","hgoal","vgoal","division","tier","totgoal","goaldif","result"
- The data is sorted by date, so the first 10 weeks of the season will be the first 10 matches for each team.

## Technical Requirements
- Language: Go 1.21+
- Inputs: Must accept CSV via stdin by filename on the command.
- Outputs: Must print CSV to stdout.

## Progress / Task List
- [ ] Parse CSV input into Match structs
- [ ] Implement Point calculation logic
- [ ] Implement Goal Average sorting
- [ ] Generate Table output
