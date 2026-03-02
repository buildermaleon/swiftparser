# SWIFTParser 🏦

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**SWIFT MT103 message parser**

</div>

## Overview

SWIFTParser parses SWIFT MT103 (Single Customer Credit Transfer) messages and extracts structured data for processing.

## Features

| Feature | Description |
|---------|-------------|
| 📄 **MT103** | Single customer transfer |
| 🔍 **Extract** | All fields parsed |
| ✅ **Validate** | Basic validation |
| 📊 **Structured** | JSON output |

## Installation

```bash
go install github.com/buildermaleon/swiftparser@latest
```

## Quick Start

```bash
# Parse MT103 message
swiftparser -m "{1:F01ABCDUS33AXXX1234567890}{2:I103DHSBKAADXXXN}{4:"
```

## Usage

```
Flags:
  -m, --message string   SWIFT MT103 message (required)
```

## MT103 Fields

| Field | Description |
|-------|-------------|
| :20: | Transaction Reference |
| :50K: | Sender Account |
| :52A: | Sender Bank |
| :32A: | Amount, Currency, Date |
| :57A: | Receiver Bank |
| :70: | Remittance Info |
| :71A: | Bank Operation Code |

## Example

```bash
$ swiftparser -m "{1:F01ABCDUS33AXXX1234567890}{2:I103DHSBKAADXXXN}{4::20:REF1234567890:50K:/12345678901234:52A:ABCDUS33:32A:USD1000,50EUR250126:57A:XYZAABB:70:INVOICE-2026-001:71A:SHA:"
🏦 SWIFT MT103 Parser v1.0.0

📋 Parsed MT103:

   Transaction Ref: REF1234567890
   Sender Account:  /12345678901234
   Sender Bank:      ABCDUS33
   Amount:          USD 1000,50
   Date:            2026-01-26
   Receiver Bank:   XYZAABB
   Remittance:      INVOICE-2026-001
   Bank Op Code:    SHA

✅ Validation:
   ✅ Message appears valid
```

## Use Cases

1. **Payment Processing**: Extract payment details
2. **Reconciliation**: Match with internal records
3. **Compliance**: Audit trail
4. **Reporting**: Extract analytics

## License

MIT License - see [LICENSE](LICENSE)

---

<div align="center">

Built with 🔥 by [Anvil](https://github.com/buildermaleon)

</div>
