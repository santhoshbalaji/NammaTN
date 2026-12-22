# Who runs my ward: the data

`backend/internal/warddata/` holds what `/my-ward` shows. It was collected on
22 December 2026 and is now edited by hand: there is no script to run.

| File | Content | Source |
| --- | --- | --- |
| `bodies.json` | 25 corporations, 146 municipalities, 479 town panchayats; 12,838 wards with the councillor, party and reservation | [State Election Commission, 2022 results](https://tnsec.tn.gov.in/tnsec_static/election_results/ulbe2022/ulbe2022.php), with later by-elections |
| | Commissioners' office e-mails and town websites | [Municipal e-mail list](https://www.tnurbantree.tn.gov.in/municipal-e-mail-ids/) |
| | Executive Officers (`eo`, a dated copy; the page reads the live list) | [Directorate of Town Panchayats, Who's Who](https://dtp.tn.gov.in/project/reports/Public/WhosWho.php) |
| `unions.json` | 388 panchayat unions, the division whose Assistant Director runs each, 12,525 village panchayats and 93 formed in 2026 | G.O. (Ms) No. 166 (19 October 2026, Annexure I) and No. 131 (27 July 2026), Rural Development Department |
| `panchayat_shapes.tsv.gz` | An outline for each village panchayat, simplified to about 40 m | TNGIS `tnrd:panchayat_boundary` |
| `warddata.go` | Terms, orders and their dates | Tamil Nadu Urban Local Bodies Act, 1998, sections 37 and 54 |

We show names and posts only. Home addresses, mobile numbers and personal
e-mail addresses that some of these pages print are left out on purpose.

## When something changes

- **A new order puts officers in charge** (rural orders end on 26 January and
  19 April 2027; councillors' terms end on 1 March 2027): update the dates and
  orders at the top of `warddata.go`. For towns, `urbanCharge` in
  `internal/handler/wards.go` needs the officer the order names.
- **A by-election or a vacancy**: edit the ward's row, `[number, name, party,
  reservation]`, in `bodies.json`.
- **A town is upgraded or renamed**: change `kind`, `name`, `ta`. Keep `slug`,
  or add a redirect, so shared links keep working.
- Move `CheckedOn` after a full check.

`go test ./internal/warddata/` checks the totals against the official ones.

The Commission's PDFs store Tamil in visual order with private-use codes for
ligatures, so copied text is wrong. The names here were decoded with a glyph
map and compared with rendered pages and with Ambur Municipality's own list.
