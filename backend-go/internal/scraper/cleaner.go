package scraper

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// CleanPrice converts currency string like "Rp1.500.000" or "Rp 9.999" into a float64
func CleanPrice(priceStr string) float64 {
	priceStr = strings.TrimSpace(priceStr)
	if priceStr == "" {
		return 0
	}

	// Remove Rp, spaces, and dots (thousands separator in IDR)
	cleaned := strings.ReplaceAll(priceStr, "Rp", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	cleaned = strings.ReplaceAll(cleaned, ".", "")
	cleaned = strings.ReplaceAll(cleaned, ",", ".") // convert decimal comma to dot if any

	price, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0
	}
	return price
}

// CleanWishlist converts string like "1.2rb" or "10k" or "850" to an integer
func CleanWishlist(wishStr string) int {
	wishStr = strings.ToLower(strings.TrimSpace(wishStr))
	wishStr = strings.ReplaceAll(wishStr, " ", "")
	wishStr = strings.ReplaceAll(wishStr, "likes", "")
	wishStr = strings.ReplaceAll(wishStr, "like", "")
	wishStr = strings.ReplaceAll(wishStr, "favorit", "")
	if wishStr == "" || wishStr == "0" {
		return 0
	}

	multiplier := 1
	hasSuffix := false

	if strings.Contains(wishStr, "rb") {
		wishStr = strings.ReplaceAll(wishStr, "rb", "")
		multiplier = 1000
		hasSuffix = true
	} else if strings.Contains(wishStr, "k") {
		wishStr = strings.ReplaceAll(wishStr, "k", "")
		multiplier = 1000
		hasSuffix = true
	} else if strings.Contains(wishStr, "jt") || strings.Contains(wishStr, "m") {
		wishStr = strings.ReplaceAll(wishStr, "jt", "")
		wishStr = strings.ReplaceAll(wishStr, "m", "")
		multiplier = 1000000
		hasSuffix = true
	}

	// Replace comma with dot for float parsing (e.g. 1,2rb -> 1.2 * 1000)
	wishStr = strings.ReplaceAll(wishStr, ",", ".")

	// Extract only numeric and dot characters
	re := regexp.MustCompile(`[0-9.]+`)
	match := re.FindString(wishStr)
	if match == "" {
		return 0
	}

	val, err := strconv.ParseFloat(match, 64)
	if err != nil {
		return 0
	}

	if hasSuffix {
		return int(val * float64(multiplier))
	}
	return int(val)
}

// CleanRating converts rating string like "4.8" to float64
func CleanRating(ratingStr string) float64 {
	ratingStr = strings.TrimSpace(ratingStr)
	if ratingStr == "" {
		return 0
	}
	rating, err := strconv.ParseFloat(ratingStr, 64)
	if err != nil {
		return 0
	}
	return rating
}

// CleanRatingCount extracts the integer count from review strings like "4.9 (Total: 4321)" or "4321"
func CleanRatingCount(countStr string) int {
	countStr = strings.TrimSpace(countStr)
	if countStr == "" {
		return 0
	}

	// If it has "total:", extract the number inside parenthesis
	if strings.Contains(strings.ToLower(countStr), "total:") {
		re := regexp.MustCompile(`total:\s*(\d+)`)
		matches := re.FindStringSubmatch(strings.ToLower(countStr))
		if len(matches) > 1 {
			val, err := strconv.Atoi(matches[1])
			if err == nil {
				return val
			}
		}
	}

	// Fallback: extract all digits
	re := regexp.MustCompile(`\d+`)
	match := re.FindString(countStr)
	if match == "" {
		return 0
	}
	val, err := strconv.Atoi(match)
	if err != nil {
		return 0
	}
	return val
}

// ParseShopDate parses "08 Aug 2018" or "12 Jan 2021" into a time.Time
func ParseShopDate(dateStr string) *time.Time {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return nil
	}

	// Tokopedia dates are typically "DD MMM YYYY" like "08 Aug 2018" or "12 Jan 2021"
	// Month names are English short forms (Jan, Feb, Mar, Apr, May, Jun, Jul, Aug, Sep, Oct, Nov, Dec)
	layout := "02 Jan 2006"
	t, err := time.Parse(layout, dateStr)
	if err != nil {
		// Try parsing Indonesian months if applicable (e.g. Agu -> Aug, Okt -> Oct, Des -> Dec)
		// Usually GQL returns English months, but we can do a mapping as fallback
		replacer := strings.NewReplacer(
			"Agu", "Aug",
			"Okt", "Oct",
			"Des", "Dec",
			"Mei", "May",
			"Nop", "Nov",
		)
		normalized := replacer.Replace(dateStr)
		t, err = time.Parse(layout, normalized)
		if err != nil {
			return nil
		}
	}
	return &t
}
