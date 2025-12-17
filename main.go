// SSV Validators Exporter
//
// This tool fetches all validators from the SSV Network API and exports them
// to a CSV file that can be imported into Google Sheets. The exported data
// includes validator details, staking amounts, and clickable links to beaconcha.in.
//
// Usage:
//
//	go run main.go
//
// The tool will create a file named 'ssv_validators.csv' in the current directory.
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ============================================================================
// Configuration
// ============================================================================

const (
	// SSV Network API endpoint for validators
	baseURL = "https://api.ssv.network/api/v4/mainnet/validators"

	// Maximum allowed by the API per request
	perPage = 1000

	// Output filename
	outputFile = "ssv_validators.csv"

	// Beaconcha.in base URL for validator links
	beaconchainBaseURL = "https://beaconcha.in/validator"

	// SSV Explorer base URL for validator links
	ssvExplorerBaseURL = "https://explorer.ssv.network/mainnet/validator"

	// HTTP client timeout
	httpTimeout = 60 * time.Second

	// Delay between API requests to avoid rate limiting
	requestDelay = 100 * time.Millisecond
)

// ============================================================================
// Data Models
// ============================================================================

// Operator represents an SSV network operator
type Operator struct {
	ID int `json:"id"`
}

// ValidatorInfo contains beacon chain validator information
type ValidatorInfo struct {
	Index            int    `json:"index"`             // Beacon chain validator index
	EffectiveBalance int64  `json:"effective_balance"` // Effective balance in Gwei
	Status           string `json:"status"`            // Beacon chain status (e.g., active_ongoing)
	ActivationEpoch  int    `json:"activation_epoch"`  // Epoch when validator was activated
}

// Validator represents an SSV network validator
type Validator struct {
	ID            int            `json:"id"`
	PublicKey     string         `json:"public_key"`
	OwnerAddress  string         `json:"owner_address"`
	Status        string         `json:"status"`
	IsValid       bool           `json:"is_valid"`
	IsLiquidated  bool           `json:"is_liquidated"`
	ValidatorInfo *ValidatorInfo `json:"validator_info"`
	CreatedAt     string         `json:"created_at"`
	Operators     []Operator     `json:"operators"`
}

// Pagination contains API pagination information
type Pagination struct {
	Total        int `json:"total"`
	Pages        int `json:"pages"`
	PerPage      int `json:"per_page"`
	Page         int `json:"page"`
	CurrentFirst int `json:"current_first"`
	CurrentLast  int `json:"current_last"`
}

// APIResponse represents the SSV API response structure
type APIResponse struct {
	Validators []Validator `json:"validators"`
	Pagination Pagination  `json:"pagination"`
}

// ============================================================================
// Main Program
// ============================================================================

func main() {
	printHeader()

	// Fetch all validators from the API
	validators, err := fetchAllValidators()
	if err != nil {
		fmt.Printf("❌ Error fetching validators: %v\n", err)
		os.Exit(1)
	}

	// Filter valid validators (not liquidated and is_valid=true)
	validValidators := filterValidValidators(validators)

	// Sort by creation date for better readability
	sortByCreatedAt(validValidators)

	// Export to CSV
	totalETH, err := exportToCSV(validValidators)
	if err != nil {
		fmt.Printf("❌ Error exporting to CSV: %v\n", err)
		os.Exit(1)
	}

	printSummary(len(validValidators), totalETH, len(validators)-len(validValidators))
}

// ============================================================================
// API Functions
// ============================================================================

// fetchAllValidators retrieves all validators from the SSV API using cursor-based pagination
func fetchAllValidators() ([]Validator, error) {
	var allValidators []Validator
	var lastID int
	batchNum := 0
	totalExpected := 0

	client := &http.Client{
		Timeout: httpTimeout,
	}

	for {
		batchNum++

		// Build URL with cursor-based pagination
		url := buildAPIURL(lastID)

		fmt.Printf("📡 Batch %d: Fetching from ID > %d...\n", batchNum, lastID)

		// Make API request
		apiResp, err := makeAPIRequest(client, url)
		if err != nil {
			return nil, fmt.Errorf("batch %d failed: %w", batchNum, err)
		}

		// Update total expected count from first response
		if totalExpected == 0 && apiResp.Pagination.Total > 0 {
			totalExpected = apiResp.Pagination.Total
			fmt.Printf("   📊 Total validators in SSV Network: %d\n", totalExpected)
		}

		// Check if we've reached the end
		if len(apiResp.Validators) == 0 {
			fmt.Println("   🎉 No more validators to fetch!")
			break
		}

		allValidators = append(allValidators, apiResp.Validators...)

		// Update cursor for next request
		lastID = apiResp.Validators[len(apiResp.Validators)-1].ID

		// Print progress
		progress := float64(len(allValidators)) / float64(totalExpected) * 100
		fmt.Printf("   ✅ Got %d validators (Total: %d / %d, %.1f%%)\n",
			len(apiResp.Validators), len(allValidators), totalExpected, progress)

		// Check if we've fetched all records
		if len(apiResp.Validators) < perPage {
			fmt.Println("   🎉 Reached last batch!")
			break
		}

		// Rate limiting delay
		time.Sleep(requestDelay)
	}

	fmt.Printf("\n📊 Total validators fetched: %d\n", len(allValidators))
	return allValidators, nil
}

// buildAPIURL constructs the API URL with appropriate pagination parameters
func buildAPIURL(lastID int) string {
	if lastID == 0 {
		return fmt.Sprintf("%s?perPage=%d", baseURL, perPage)
	}
	return fmt.Sprintf("%s?perPage=%d&lastId=%d&pageDirection=next", baseURL, perPage, lastID)
}

// makeAPIRequest performs an HTTP GET request to the SSV API
func makeAPIRequest(client *http.Client, url string) (*APIResponse, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "SSV-Validators-Exporter/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("parsing JSON response: %w", err)
	}

	return &apiResp, nil
}

// ============================================================================
// Data Processing Functions
// ============================================================================

// filterValidValidators returns only validators that are valid and not liquidated
func filterValidValidators(validators []Validator) []Validator {
	var valid []Validator
	for _, v := range validators {
		if v.IsValid && !v.IsLiquidated {
			valid = append(valid, v)
		}
	}
	return valid
}

// sortByCreatedAt sorts validators by creation date (oldest first)
func sortByCreatedAt(validators []Validator) {
	sort.Slice(validators, func(i, j int) bool {
		return validators[i].CreatedAt < validators[j].CreatedAt
	})
}

// formatOperatorIDs joins operator IDs with pipe separator
func formatOperatorIDs(operators []Operator) string {
	if len(operators) == 0 {
		return ""
	}
	ids := make([]string, len(operators))
	for i, op := range operators {
		ids[i] = strconv.Itoa(op.ID)
	}
	return strings.Join(ids, "|")
}

// formatCreatedAt converts ISO 8601 timestamp to readable format
func formatCreatedAt(timestamp string) string {
	if t, err := time.Parse(time.RFC3339, timestamp); err == nil {
		return t.Format("2006-01-02 15:04:05")
	}
	return timestamp
}

// createBeaconchainLink creates a Google Sheets HYPERLINK formula for validator index
func createBeaconchainLink(index int) string {
	if index <= 0 {
		return ""
	}
	return fmt.Sprintf(`=HYPERLINK("%s/%d", "%d")`, beaconchainBaseURL, index, index)
}

// createSSVExplorerLink creates a Google Sheets HYPERLINK formula for SSV Explorer
func createSSVExplorerLink(publicKey string) string {
	if publicKey == "" {
		return ""
	}
	// Add 0x prefix if not present
	if len(publicKey) > 0 && publicKey[:2] != "0x" {
		publicKey = "0x" + publicKey
	}
	return fmt.Sprintf(`=HYPERLINK("%s/%s", "View on SSV Explorer")`, ssvExplorerBaseURL, publicKey)
}

// gweiToETH converts Gwei to ETH
func gweiToETH(gwei int64) float64 {
	return float64(gwei) / 1e9
}

// ============================================================================
// CSV Export Functions
// ============================================================================

// exportToCSV writes validators to a CSV file and returns total ETH staked
func exportToCSV(validators []Validator) (float64, error) {
	file, err := os.Create(outputFile)
	if err != nil {
		return 0, fmt.Errorf("creating file: %w", err)
	}
	defer file.Close()

	// Write UTF-8 BOM for Excel/Google Sheets compatibility
	if _, err := file.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return 0, fmt.Errorf("writing BOM: %w", err)
	}

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header row
	if err := writer.Write(getCSVHeader()); err != nil {
		return 0, fmt.Errorf("writing header: %w", err)
	}

	// Write data rows and calculate total balance
	var totalBalanceGwei int64
	for i, v := range validators {
		row, balanceGwei := createCSVRow(i+1, v)
		totalBalanceGwei += balanceGwei

		if err := writer.Write(row); err != nil {
			return 0, fmt.Errorf("writing row %d: %w", i+1, err)
		}
	}

	return gweiToETH(totalBalanceGwei), nil
}

// getCSVHeader returns the CSV column headers
func getCSVHeader() []string {
	return []string{
		"No.",
		"Public Key",
		"Owner Address",
		"SSV Validator Status",
		"Validator Index",
		"Effective Balance (ETH)",
		"Effective Balance (Gwei)",
		"BeaconChain Status",
		"SSV Operator IDs",
		"SSV Explorer Link",
		"Created At",
	}
}

// createCSVRow creates a CSV row for a validator and returns the effective balance
func createCSVRow(rowNum int, v Validator) ([]string, int64) {
	var effectiveBalanceGwei int64
	var effectiveBalanceETH float64
	var validatorIndexLink string
	var validatorStatus string

	if v.ValidatorInfo != nil {
		effectiveBalanceGwei = v.ValidatorInfo.EffectiveBalance
		effectiveBalanceETH = gweiToETH(effectiveBalanceGwei)
		validatorIndexLink = createBeaconchainLink(v.ValidatorInfo.Index)
		validatorStatus = v.ValidatorInfo.Status
	}

	row := []string{
		strconv.Itoa(rowNum),
		v.PublicKey,
		v.OwnerAddress,
		v.Status,
		validatorIndexLink,
		fmt.Sprintf("%.9f", effectiveBalanceETH),
		strconv.FormatInt(effectiveBalanceGwei, 10),
		validatorStatus,
		formatOperatorIDs(v.Operators),
		createSSVExplorerLink(v.PublicKey),
		formatCreatedAt(v.CreatedAt),
	}

	return row, effectiveBalanceGwei
}

// ============================================================================
// Output Functions
// ============================================================================

// printHeader prints the program header
func printHeader() {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║           SSV Network Validators Exporter v1.0               ║")
	fmt.Println("║   Export all validators to CSV for Google Sheets import      ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("🔗 API: ", baseURL)
	fmt.Println("📄 Output: ", outputFile)
	fmt.Println()
	fmt.Println("Using cursor-based pagination (lastId + pageDirection)")
	fmt.Println("════════════════════════════════════════════════════════════════")
	fmt.Println()
}

// printSummary prints the final summary
func printSummary(validCount int, totalETH float64, filteredCount int) {
	fmt.Println()
	fmt.Printf("✅ Valid validators (not liquidated): %d\n", validCount)
	fmt.Printf("❌ Filtered out: %d (liquidated or invalid)\n", filteredCount)
	fmt.Println()
	fmt.Println("════════════════════════════════════════════════════════════════")
	fmt.Println("                         📈 SUMMARY                             ")
	fmt.Println("════════════════════════════════════════════════════════════════")
	fmt.Printf("  Total Valid Validators:    %d\n", validCount)
	fmt.Printf("  Total Effective Balance:   %.2f ETH\n", totalETH)
	fmt.Printf("  Total Effective Balance:   %.0f Gwei\n", totalETH*1e9)
	fmt.Println("════════════════════════════════════════════════════════════════")
	fmt.Println()
	fmt.Printf("✅ CSV file saved to: %s\n", outputFile)
	fmt.Println()
	fmt.Println("📋 Import to Google Sheets:")
	fmt.Println("   1. Open Google Sheets")
	fmt.Println("   2. File → Import → Upload")
	fmt.Println("   3. Select the CSV file")
	fmt.Println("   4. Choose 'Comma' as separator")
	fmt.Println()
	fmt.Println("💡 Tips:")
	fmt.Println("   • Validator Index column contains clickable links to beaconcha.in")
	fmt.Println("   • Use =SUM(F:F) to calculate total ETH staked")
	fmt.Println("   • Use =COUNTIF(D:D, \"Active\") to count active validators")
}
