package commands

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

// ImportExcel streams 1M rows from ../data_1m.xlsx into MySQL.
type ImportExcel struct{}

func (*ImportExcel) Name() string        { return "import:excel" }
func (*ImportExcel) Description() string { return "Import 1M Excel rows into MySQL" }

func (*ImportExcel) Run(ctx context.Context, c *console.Console) error {
	start := time.Now()
	database := db.From(ctx)

	if _, err := database.Exec(ctx, "TRUNCATE TABLE employees"); err != nil {
		return fmt.Errorf("truncate employees: %w", err)
	}

	f, err := excelize.OpenFile("../data_1m.xlsx")
	if err != nil {
		return fmt.Errorf("open excel: %w", err)
	}
	defer f.Close()

	rows, err := f.Rows("Sheet1")
	if err != nil {
		return fmt.Errorf("open sheet rows: %w", err)
	}
	defer rows.Close()

	const batchSize = 1000
	const cols = 9
	placeholders := strings.Repeat("(?,?,?,?,?,?,?,?,?),", batchSize-1) + "(?,?,?,?,?,?,?,?,?)"
	fullInsertSQL := "INSERT INTO employees (name, email, department, salary, status, phone, city, country, notes) VALUES " + placeholders

	args := make([]any, 0, batchSize*cols)
	total := 0
	rowIdx := 0

	for rows.Next() {
		row, err := rows.Columns()
		if err != nil {
			return fmt.Errorf("read row %d: %w", rowIdx, err)
		}
		rowIdx++
		if rowIdx == 1 {
			continue // skip header
		}
		if len(row) < cols {
			continue
		}
		salary, _ := strconv.Atoi(row[3])
		args = append(args, row[0], row[1], row[2], salary, row[4], row[5], row[6], row[7], row[8])
		total++

		if total%batchSize == 0 {
			if _, err := database.Exec(ctx, fullInsertSQL, args...); err != nil {
				return fmt.Errorf("insert batch at %d: %w", total, err)
			}
			args = args[:0]
		}
	}
	if err := rows.Error(); err != nil {
		return fmt.Errorf("rows iteration: %w", err)
	}

	if len(args) > 0 {
		rem := len(args) / cols
		remPlaceholders := strings.Repeat("(?,?,?,?,?,?,?,?,?),", rem-1) + "(?,?,?,?,?,?,?,?,?)"
		remSQL := "INSERT INTO employees (name, email, department, salary, status, phone, city, country, notes) VALUES " + remPlaceholders
		if _, err := database.Exec(ctx, remSQL, args...); err != nil {
			return fmt.Errorf("insert final batch: %w", err)
		}
	}

	c.Line(fmt.Sprintf("Imported %d rows in %v", total, time.Since(start)))
	return nil
}
