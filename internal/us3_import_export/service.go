package us3_import_export

import (
	"bytes"
	"encoding/csv"
	"errors"
	"strings"

	"github.com/xuri/excelize/v2"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ImportCSV(data []byte) error {
	reader := csv.NewReader(strings.NewReader(string(data)))
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}
	if len(records) < 2 {
		return errors.New("invalid CSV format")
	}
	// Process records and insert to DB
	// For simplicity, assume first row is header
	for _, record := range records[1:] {
		// Parse record to Vendor struct and insert
		// This is simplified
		_ = record
	}
	return nil
}

func (s *Service) ImportXLS(data []byte) error {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return errors.New("no sheets in XLS file")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return err
	}
	if len(rows) < 2 {
		return errors.New("invalid XLS format")
	}
	// Process rows and insert to DB
	for _, row := range rows[1:] {
		// Parse row to Vendor struct and insert
		_ = row
	}
	return nil
}

func (s *Service) ExportCSV() ([]byte, error) {
	// Fetch vendors from DB
	// For simplicity, return empty
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Write([]string{"supplier_number", "parent_company"}) // headers
	writer.Flush()
	return buf.Bytes(), nil
}

func (s *Service) ExportXLS() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Vendors"
	f.SetCellValue(sheetName, "A1", "supplier_number")
	f.SetCellValue(sheetName, "B1", "parent_company")

	var buf bytes.Buffer
	err := f.Write(&buf)
	return buf.Bytes(), err
}
