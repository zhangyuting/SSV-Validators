# SSV Network Validators Exporter

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Go tool that fetches all validators from the [SSV Network](https://ssv.network/) API and exports them to a CSV file optimized for Google Sheets import.

## Features

- 🚀 **Complete Data Export**: Fetches all validators using cursor-based pagination (bypasses API limits)
- 📊 **Google Sheets Ready**: Generates CSV with proper formatting and UTF-8 BOM
- 🔗 **Clickable Links**: Validator indices are hyperlinks to [beaconcha.in](https://beaconcha.in/)
- 📈 **Smart Filtering**: Automatically excludes liquidated and invalid validators
- ⚡ **Progress Tracking**: Real-time progress display during data fetching

## Output Data

The exported CSV includes the following columns:

| Column | Description |
|--------|-------------|
| No. | Row number |
| Public Key | Validator's BLS public key |
| Owner Address | Ethereum address of the validator owner |
| SSV Validator Status | SSV Network status (Active, Inactive) |
| Validator Index | Beacon chain index (clickable link to beaconcha.in) |
| Effective Balance (ETH) | Staked ETH amount |
| Effective Balance (Gwei) | Staked amount in Gwei |
| BeaconChain Status | Beacon chain status (e.g., active_ongoing, withdrawal_done) |
| SSV Operator IDs | SSV operators running this validator (separated by `\|`) |
| SSV Explorer Link | Clickable link to view validator on SSV Explorer |
| Created At | Timestamp when validator was registered |

## Installation

### Prerequisites

- Go 1.21 or higher

### Clone and Run

```bash
git clone https://github.com/yourusername/SSV-Validators.git
cd SSV-Validators
go run main.go
```

### Build Binary

```bash
go build -o ssv-validators main.go
./ssv-validators
```

## Usage

Simply run the tool:

```bash
go run main.go
```

The tool will:
1. Connect to the SSV Network API
2. Fetch all validators using pagination
3. Filter out liquidated/invalid validators
4. Export data to `ssv_validators.csv`

### Sample Output

```
╔══════════════════════════════════════════════════════════════╗
║           SSV Network Validators Exporter v1.0               ║
║   Export all validators to CSV for Google Sheets import      ║
╚══════════════════════════════════════════════════════════════╝

🔗 API:  https://api.ssv.network/api/v4/mainnet/validators
📄 Output:  ssv_validators.csv

Using cursor-based pagination (lastId + pageDirection)
════════════════════════════════════════════════════════════════

📡 Batch 1: Fetching from ID > 0...
   📊 Total validators in SSV Network: 136906
   ✅ Got 1000 validators (Total: 1000 / 136906, 0.7%)
...

════════════════════════════════════════════════════════════════
                         📈 SUMMARY                             
════════════════════════════════════════════════════════════════
  Total Valid Validators:    136904
  Total Effective Balance:   4792213.00 ETH
════════════════════════════════════════════════════════════════
```

## Importing to Google Sheets

1. Open [Google Sheets](https://sheets.google.com)
2. Go to **File → Import → Upload**
3. Select the generated `ssv_validators.csv` file
4. Choose **Comma** as the separator
5. Click **Import data**

### Tips for Google Sheets

- **Calculate total ETH staked**: Use `=SUM(F:F)`
- **Count active validators**: Use `=COUNTIF(D:D, "Active")`
- **Validator Index column**: Click any index to open the validator page on [beaconcha.in](https://beaconcha.in/)
- **SSV Explorer Link column**: Click to view validator details on [SSV Explorer](https://explorer.ssv.network/)

## API Reference

This tool uses the [SSV Network API](https://api.ssv.network/documentation/):

- **Endpoint**: `GET /api/v4/mainnet/validators`
- **Pagination**: Cursor-based (`lastId` + `pageDirection=next`)
- **Max per page**: 1000

## Data Filtering

The tool automatically filters out:
- ❌ Validators with `is_liquidated: true`
- ❌ Validators with `is_valid: false`

## Performance

- Fetches ~137,000 validators in approximately 3-4 minutes
- Uses 100ms delay between requests to respect rate limits
- Cursor-based pagination for efficient data retrieval

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## Acknowledgments

- [SSV Network](https://ssv.network/) for providing the API
- [beaconcha.in](https://beaconcha.in/) for validator explorer

## Disclaimer

This tool is for informational purposes only. Always verify data accuracy before making any decisions based on the exported data.
