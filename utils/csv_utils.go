package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

// writeSymbolsToTLS writes only the symbol values to a TLS file in the specified directory
// file name: name of file (no need to write file extension)
// where::
// "ow" : `C:\Users\madar\OneDrive\Desktop\scan_results\weekly\once_a_week`
// "daily/tl" : `C:\Users\madar\OneDrive\Desktop\scan_results\daily\tl_patt`
// "daily/ec" : `C:\Users\madar\OneDrive\Desktop\scan_results\daily\ec`
// "timing" : `C:\Users\madar\OneDrive\Desktop\scan_results\daily\timing`
func WriteSymbolsToTLS(symbols []string, filename string, where string) error {

	// Define the target directory
	var scanDir string
	switch where {
	case "ow":
		scanDir = `C:\Users\madar\OneDrive\Desktop\scan_results\weekly\once_a_week`
	case "daily/tl":
		scanDir = `C:\Users\madar\OneDrive\Desktop\scan_results\daily\tl_patt`
	case "daily/ec":
		scanDir = `C:\Users\madar\OneDrive\Desktop\scan_results\daily\ec`
	case "timing":
		scanDir = `C:\Users\madar\OneDrive\Desktop\scan_results\daily\timing`
	}

	// Create the full file path
	fullPath := filepath.Join(scanDir, filename+".tls")

	// Create the file
	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("error creating file: %v", err)
	}
	defer file.Close()

	// Write symbols to file
	for _, value := range symbols {
		_, err := file.WriteString(value + "\n")
		if err != nil {
			return fmt.Errorf("error writing to file: %v", err)
		}
	}

	return nil
}
