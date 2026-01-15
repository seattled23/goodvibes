package review

import (
	"log"
	"os"
)

var (
	// debug is a flag to enable/disable debug logging.
	// It is controlled by the REVIEW_DEBUG environment variable.
	debug = os.Getenv("REVIEW_DEBUG") == "1"
)

// logf prints a formatted debug message if the debug flag is set.
func logf(format string, v ...interface{}) {
	if debug {
		log.Printf(format, v...)
	}
}
