package sub

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/hurried9326/mcui/internal/master/model"
)

// Additional display hints only. Never infer membership for region filters.
var flagHints = []struct {
	code    string
	pattern *regexp.Regexp
}{
	{"GB", regexp.MustCompile(`(?i)英国|英國|伦敦|倫敦|london|united kingdom|\b(UK|GB)\d*\b`)},
	{"DE", regexp.MustCompile(`(?i)德国|德國|法兰克福|法蘭克福|germany|frankfurt|\bDE\d*\b`)},
	{"FR", regexp.MustCompile(`(?i)法国|法國|巴黎|france|paris|\bFR\d*\b`)},
	{"NL", regexp.MustCompile(`(?i)荷兰|荷蘭|阿姆斯特丹|netherlands|amsterdam|\bNL\d*\b`)},
	{"CA", regexp.MustCompile(`(?i)加拿大|多伦多|多倫多|温哥华|溫哥華|canada|toronto|vancouver|\bCA\d*\b`)},
	{"AU", regexp.MustCompile(`(?i)澳大利亚|澳大利亞|澳洲|悉尼|雪梨|australia|sydney|\bAU\d*\b`)},
	{"RU", regexp.MustCompile(`(?i)俄罗斯|俄羅斯|莫斯科|russia|moscow|\bRU\d*\b`)},
	{"CN", regexp.MustCompile(`(?i)中国|中國|大陆|大陸|北京|上海|广州|廣州|深圳|china|\bCN\d*\b`)},
	{"MO", regexp.MustCompile(`(?i)澳门|澳門|maca[ou]|\bMO\d*\b`)},
	{"ID", regexp.MustCompile(`(?i)印尼|印度尼西[亚亞]|雅加达|雅加達|indonesia|jakarta|\bID\d+\b`)},
	{"IN", regexp.MustCompile(`(?i)印度|孟买|孟買|\bindia\b|mumbai|\bIN\d+\b`)},
	{"MY", regexp.MustCompile(`(?i)马来西亚|馬來西亞|吉隆坡|malaysia|kuala lumpur|\bMY\d+\b`)},
	{"PH", regexp.MustCompile(`(?i)菲律宾|菲律賓|马尼拉|馬尼拉|philippines|manila|\bPH\d*\b`)},
	{"TH", regexp.MustCompile(`(?i)泰国|泰國|曼谷|thailand|bangkok|\bTH\d*\b`)},
	{"VN", regexp.MustCompile(`(?i)越南|vietnam|\bVN\d*\b`)},
}

func flagRegion(name string) string {
	name = strings.ReplaceAll(name, "_", " ")
	if region := inferRegion(name); region != "" {
		return region
	}
	for _, hint := range flagHints {
		if hint.pattern.MatchString(name) {
			return hint.code
		}
	}
	return ""
}

func localFlagRegion(display, remark string, node model.Node) string {
	if region := flagRegion(display); region != "" {
		return region
	}
	if display != remark {
		if region := flagRegion(remark); region != "" {
			return region
		}
	}
	var asset struct {
		Region string `json:"region"`
	}
	if node.AssetJSON != "" && json.Unmarshal([]byte(node.AssetJSON), &asset) == nil {
		region := strings.ToUpper(strings.TrimSpace(asset.Region))
		if isRegionCode(region) {
			return region
		}
		if code := flagRegion(region); code != "" {
			return code
		}
	}
	return flagRegion(node.Name)
}
