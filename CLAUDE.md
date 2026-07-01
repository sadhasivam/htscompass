# CLAUDE.md

## Project

Build a minimal U.S. HTS code validation tool.

This is not an HS-code classification engine. The shipment system already provides a claimed U.S. import HTS code. The application only validates that the submitted code is structurally valid, exists in the imported USITC CSV data, is declarable, and returns the official metadata from the CSV.

## MVP Scope

- Language: Go
- HTTP router: `github.com/go-chi/chi/v5`
- Database: DuckDB embedded file
- UI: one embedded HTML page
- Data source: downloaded USITC HTS CSV
- Primary API: `POST /api/validate`
- No AI classification in the MVP
- No product-title/description-to-HS prediction in the MVP
- No multi-country support in the MVP
- U.S. imports only

## CSV Input

Expected USITC CSV columns:

```csv
HTS Number,Indent,Description,Unit of Quantity,General Rate of Duty,Special Rate of Duty,Column 2 Rate of Duty,Quota Quantity,Additional Duties
```

Example:

```csv
"0101.21.00.10","3","Males","[""No.""]","","","","",""
"0101.21.00.20","3","Females","[""No.""]","","","","",""
```

Treat all CSV columns as strings on import. Duty fields may contain mixed text, percentages, blanks, or compound rates.

## Database

Use a single DuckDB file, for example:

```text
hts.duckdb
```

Create one normalized table:

```sql
create table if not exists hts_code (
  hts_number text not null,
  hts_digits text primary key,
  chapter text,
  heading text,
  subheading text,
  hts8 text,
  indent integer,
  description text,
  unit_of_quantity text,
  general_rate_of_duty text,
  special_rate_of_duty text,
  column2_rate_of_duty text,
  quota_quantity text,
  additional_duties text,
  is_declarable boolean,
  imported_at timestamp default current_timestamp
);

create index if not exists idx_hts_code_digits on hts_code(hts_digits);
```

Normalize `HTS Number` by removing all non-digits:

```text
0101.21.00.10 -> 0101210010
```

Derived fields:

```text
chapter    = first 2 digits
heading    = first 4 digits
subheading = first 6 digits
hts8       = first 8 digits
```

For MVP:

```text
is_declarable = length(hts_digits) == 10
```

## Import Command

Support a CLI command:

```bash
htsval import ./hts.csv ./hts.duckdb
```

Import behavior:

1. Open or create the DuckDB file.
2. Drop/recreate `hts_code` for MVP simplicity.
3. Load the CSV with DuckDB `read_csv`.
4. Use `all_varchar = true`.
5. Use `sample_size = -1`.
6. Normalize HTS code into `hts_digits`.
7. Create index on `hts_digits`.

Import SQL shape:

```sql
insert into hts_code
select
  "HTS Number" as hts_number,
  regexp_replace("HTS Number", '[^0-9]', '', 'g') as hts_digits,
  substr(regexp_replace("HTS Number", '[^0-9]', '', 'g'), 1, 2) as chapter,
  substr(regexp_replace("HTS Number", '[^0-9]', '', 'g'), 1, 4) as heading,
  substr(regexp_replace("HTS Number", '[^0-9]', '', 'g'), 1, 6) as subheading,
  substr(regexp_replace("HTS Number", '[^0-9]', '', 'g'), 1, 8) as hts8,
  try_cast("Indent" as integer) as indent,
  "Description" as description,
  "Unit of Quantity" as unit_of_quantity,
  "General Rate of Duty" as general_rate_of_duty,
  "Special Rate of Duty" as special_rate_of_duty,
  "Column 2 Rate of Duty" as column2_rate_of_duty,
  "Quota Quantity" as quota_quantity,
  "Additional Duties" as additional_duties,
  length(regexp_replace("HTS Number", '[^0-9]', '', 'g')) = 10 as is_declarable,
  current_timestamp
from read_csv(
  ?,
  header = true,
  all_varchar = true,
  sample_size = -1
);
```

## Server Command

Support:

```bash
htsval serve ./hts.duckdb
```

Default address:

```text
localhost:8080
```

Routes:

```text
GET  /
GET  /health
GET  /api/lookup/{htsCode}
POST /api/validate
```

## Validation API

Endpoint:

```http
POST /api/validate
```

Request:

```json
{
  "htsCode": "0101.21.00.10",
  "entryDate": "2026-07-01",
  "unitOfMeasure": "No."
}
```

Required field:

```text
htsCode
```

Optional fields:

```text
entryDate
unitOfMeasure
shipmentId
lineId
```

Response for valid code:

```json
{
  "inputCode": "0101.21.00.10",
  "normalizedCode": "0101210010",
  "status": "VALID",
  "checks": {
    "syntaxValid": true,
    "exists": true,
    "declarable": true,
    "unitKnown": true
  },
  "commodity": {
    "htsNumber": "0101.21.00.10",
    "description": "Males",
    "chapter": "01",
    "heading": "0101",
    "subheading": "010121",
    "hts8": "01012100",
    "unitOfQuantity": "[\"No.\"]",
    "generalRateOfDuty": "",
    "specialRateOfDuty": "",
    "column2RateOfDuty": "",
    "quotaQuantity": "",
    "additionalDuties": ""
  },
  "messages": []
}
```

Response for invalid syntax:

```json
{
  "inputCode": "ABC",
  "normalizedCode": "",
  "status": "INVALID_SYNTAX",
  "checks": {
    "syntaxValid": false,
    "exists": false,
    "declarable": false,
    "unitKnown": false
  },
  "commodity": null,
  "messages": [
    {
      "code": "INVALID_SYNTAX",
      "severity": "ERROR",
      "message": "U.S. import HTS code must normalize to exactly 10 digits."
    }
  ]
}
```

## Validation Rules

Validation sequence:

1. Normalize input code by removing all non-digits.
2. Syntax is valid only when normalized code has exactly 10 digits.
3. Lookup normalized code in `hts_code.hts_digits`.
4. If no row is found, return `NOT_FOUND`.
5. If row exists but `is_declarable` is false, return `NOT_DECLARABLE`.
6. If row exists and is declarable, return `VALID`.
7. If `additional_duties` is non-empty, return `WARNING` instead of `VALID`.
8. If `unitOfMeasure` is provided and does not appear in `unit_of_quantity`, add a warning message.

Status values:

```text
VALID
WARNING
INVALID_SYNTAX
NOT_FOUND
NOT_DECLARABLE
```

## Lookup API

Endpoint:

```http
GET /api/lookup/{htsCode}
```

Behavior:

1. Normalize path value.
2. Validate it has exactly 10 digits.
3. Return matching `hts_code` row or 404.

## Embedded HTML

Use Go `embed`:

```go
//go:embed web/index.html
var indexHTML string
```

The HTML page should provide:

- HTS code input
- Optional unit of measure input
- Validate button
- JSON result display

Do not build a complex UI for MVP.

## Go Package Shape

Suggested structure:

```text
cmd/htsval/main.go
internal/db/db.go
internal/hts/importer.go
internal/hts/repository.go
internal/hts/service.go
internal/http/server.go
web/index.html
go.mod
```

Keep the code small and direct. Avoid adding frameworks beyond chi and DuckDB.

## Implementation Notes

- Use `database/sql`.
- Import DuckDB with blank import:

```go
import _ "github.com/duckdb/duckdb-go/v2"
```

- Use prepared statements or parameterized queries for lookups.
- Do not parse duty expressions in the MVP.
- Return duty fields exactly as imported.
- Do not attempt product classification.
- Do not call OpenAI or any LLM.
- Do not add authentication in the MVP.
- Do not add Docker unless explicitly requested.
- Keep all code ASCII.

## Future Enhancements

Possible later additions:

- Batch validation endpoint
- Daily CSV refresh with version history
- Historical validation by entry date
- CBP CROSS ruling evidence lookup
- Section 301 / additional duty rule enrichment
- PGA/document flags if a reliable source is available
- Multi-jurisdiction support for UK/EU
- Product description sanity check

Do not implement future enhancements in the MVP unless explicitly requested.
