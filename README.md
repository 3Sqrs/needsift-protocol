# NeedSift ranking protocol

This repository publishes the Go calculations used by [NeedSift](https://needsift.com). The first publication was on December 27, 2026.

Start with [calculateRanking](protocol.go) and [the test cases](protocol_test.go). Run `go test ./...` with Go 1.24 or later. To try your own inputs, edit a test and run it again. No API key or database is required.

| Input | Maximum points |
| --- | ---: |
| Uptime and response time | 20 |
| Maintenance recency | 25 |
| Website quality | 15 |
| Social activity | 10 |
| Listing completeness | 15 |
| Community votes | 15 |

An untracked social profile contributes 3 points. Votes cast within 24 hours of account creation carry a weight of 0.25. Community points grow logarithmically and stop at 15.

The score and the display order are separate. See `approvedProductOrder` for the catalog order. Verified listings come first. Within each group, the catalog sorts by score, raw vote count, creation time and product ID, all descending.

The source application exports named declarations to this repository after changes on its main branch. The export excludes network collection, user data, database access and the application UI. This lets readers reproduce the math from inputs they supply. Publication time and production deployment time can differ.
