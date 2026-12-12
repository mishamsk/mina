# Recorded BLS Responses

- Each file is one BLS Public Data API v2 answer, reformatted only to the repository JSON style, for CPI-U, all items, not seasonally adjusted (`CUUR<area>SA0`), for 2025, recorded on 2026-12-11 without a registration key.
- Together they cover every catalog area. October 2025 was not published because of the 2025 lapse in appropriations: the 19 series that publish monthly or in even months list it as `-`, and the 9 metro series that publish in odd months have no October row.
- `FakeBLS.LoadRecorded` serves their rows; tests never reach BLS.
