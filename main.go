package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

var swiftMessage string

func main() {
	rootCmd := &cobra.Command{
		Use:   "swiftparser",
		Short: "SWIFT Message Parser (MT103)",
		Run:   parseSWIFT,
	}
	rootCmd.Flags().StringVarP(&swiftMessage, "message", "m", "", "SWIFT MT103 message")
	rootCmd.MarkFlagRequired("message")
	rootCmd.Execute()
}

type SWIFTMT103 struct {
	TransactionType string // :20:
	Sender          string // :50K:
	Receiver        string // :52A:
	Amount          string // :32A:
	Currency        string
	Date            string
	SenderBank      string // :53A:
	ReceiverBank    string // :57A:
	Remittance      string // :70:
	BankOpCode      string // :71A:
}

func parseSWIFT(cmd *cobra.Command, args []string) {
	fmt.Printf("🏦 SWIFT MT103 Parser v1.0.0\n\n")
	
	msg := swiftMessage
	
	// Parse fields
	mt103 := extractField(msg, ":20:")
	sender := extractField(msg, ":50K:")
	senderAddr := extractFieldAddr(msg, ":50:")
	receiver := extractField(msg, ":52A:")
	amountCurr := extractField(msg, ":32A:")
	receiverBank := extractField(msg, ":57A:")
	remittance := extractField(msg, ":70:")
	bankOpCode := extractField(msg, ":71A:")
	
	// Parse amount and date from :32A:
	currency := ""
	date := ""
	amount := ""
	if len(amountCurr) >= 6 {
		currency = amountCurr[:3]
		date = amountCurr[3:9]
		amount = amountCurr[9:]
	}
	
	fmt.Printf("📋 Parsed MT103:\n\n")
	fmt.Printf("   Transaction Ref: %s\n", mt103)
	fmt.Printf("   Sender:          %s\n", cleanAddress(senderAddr))
	fmt.Printf("   Sender Account:  %s\n", sender)
	fmt.Printf("   Receiver Bank:  %s\n", receiver)
	fmt.Printf("   Beneficiary:    %s\n", receiverBank)
	fmt.Printf("   Amount:         %s %s\n", currency, amount)
	fmt.Printf("   Date:           %s\n", formatSWIFTDate(date))
	fmt.Printf("   Remittance:     %s\n", remittance)
	fmt.Printf("   Bank Op Code:   %s\n", bankOpCode)
	
	// Validate
	fmt.Printf("\n✅ Validation:\n")
	if currency == "" {
		fmt.Printf("   ❌ Missing currency\n")
	}
	if amount == "" {
		fmt.Printf("   ❌ Missing amount\n")
	}
	if sender == "" {
		fmt.Printf("   ❌ Missing sender\n")
	}
	if currency != "" && currency != "USD" && currency != "EUR" && currency != "GBP" {
		fmt.Printf("   ⚠️  Unusual currency: %s\n", currency)
	}
	
	if currency != "" && amount != "" && sender != "" {
		fmt.Printf("\n   ✅ Message appears valid\n")
	}
}

func extractField(msg, field string) string {
	re := regexp.MustCompile(fmt.Sprintf(`%s([^\n]+)`, regexp.QuoteMeta(field)))
	match := re.FindStringSubmatch(msg)
	if match != nil {
		return strings.TrimSpace(match[1])
	}
	return ""
}

func extractFieldAddr(msg, field string) string {
	re := regexp.MustCompile(fmt.Sprintf(`%s([^:]+)`, regexp.QuoteMeta(field)))
	match := re.FindStringSubmatch(msg)
	if match != nil {
		return strings.TrimSpace(match[1])
	}
	return ""
}

func cleanAddress(addr string) string {
	// Clean up address format
	addr = strings.ReplaceAll(addr, "\n", " ")
	addr = strings.ReplaceAll(addr, "  ", " ")
	return strings.TrimSpace(addr)
}

func formatSWIFTDate(date string) string {
	if len(date) == 6 {
		return fmt.Sprintf("20%s-%s-%s", date[0:2], date[2:4], date[4:6])
	}
	return date
}
