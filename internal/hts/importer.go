package hts

import (
	"context"
	"database/sql"
	"fmt"
)

const schemaSQL = `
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
`

const dropSQL = `drop table if exists hts_code;`

const indexSQL = `create index if not exists idx_hts_code_digits on hts_code(hts_digits);`

const insertSQL = `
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
)
where "HTS Number" is not null
  and regexp_replace("HTS Number", '[^0-9]', '', 'g') != ''
  and regexp_replace("HTS Number", '[^0-9]', '', 'g') not in (
    select hts_digits from hts_code
  );
`

func Import(ctx context.Context, db *sql.DB, csvPath string) (int64, error) {
	if _, err := db.ExecContext(ctx, dropSQL); err != nil {
		return 0, fmt.Errorf("drop table: %w", err)
	}
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return 0, fmt.Errorf("create table: %w", err)
	}
	res, err := db.ExecContext(ctx, insertSQL, csvPath)
	if err != nil {
		return 0, fmt.Errorf("insert csv: %w", err)
	}
	if _, err := db.ExecContext(ctx, indexSQL); err != nil {
		return 0, fmt.Errorf("create index: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}
