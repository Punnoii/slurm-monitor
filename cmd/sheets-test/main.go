package main

import (
	"context"
	"fmt"
	"log"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

func main() {
	ctx := context.Background()

	srv, err := sheets.NewService(
		ctx,
		option.WithCredentialsFile(".config/service-account.json"),
	)
	if err != nil {
		log.Fatal(err)
	}

	spreadsheetID := "1MnljaMXIF_TTTn-nxX-9_Kl9IYwz6jUfm4W8tLkqeEg"

	values := &sheets.ValueRange{
		Values: [][]interface{}{
			{"slurm-monitor test", "connected"},
		},
	}

	_, err = srv.Spreadsheets.Values.Update(
		spreadsheetID,
		"Sheet1!A1:B1",
		values,
	).ValueInputOption("RAW").Do()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Google Sheets update successful")
}
