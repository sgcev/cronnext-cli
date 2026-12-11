# cronnext-cli

Small experiment in turning cron strings into concrete timestamps. The trigger
was a nightly CSV export: the line said `0,15,30,45 * * * *` and nobody could
say when the next dump would land without counting on their fingers.

## What it does

- Parses the classic five fields: minute, hour, day of month, month, weekday.
- Accepts lists (`1,5,9`), ranges (`9-17`), steps (`*/15`, `0-30/10`) and mixes.
- Applies the usual day rule: when day-of-month and weekday are both restricted,
  a match on either one is enough.
- Prints CSV rows (`expression,index,next_run`) so results paste into a sheet.
- Takes expressions from argv, or one per line on stdin when argv is empty.

## Usage

go run . "0,15,30,45 * * * *" --count 3 --from 2024-03-01T09:07:00Z

expression,index,next_run
0,15,30,45 * * * *,1,2024-03-01 09:15
0,15,30,45 * * * *,2,2024-03-01 09:30
0,15,30,45 * * * *,3,2024-03-01 09:45

Piping works too, with `#` lines skipped as notes:

printf '# export slots\n*/10 * * * *\n30 2 * * 1\n' | go run . --count 2

## Caveats

- No seconds field, no `@daily`-style macros, no `?` placeholder.
- Sunday may be written as 0 or 7; both map to the same day.
- The search gives up after five years, so impossible dates such as
  `0 0 30 2 *` return no rows instead of an error.
- Time zones come from the anchor value; DST gaps are handled naively.
- Steps are applied inside the field range, not from the previous item.
- Exit codes: 0 on success, 1 for a bad expression, 2 for bad flags.

## Tests

go test ./...
