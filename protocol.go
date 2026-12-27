// Code generated from NeedSift's ranking implementation.
package protocol

import (
	"math"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var scriptPattern = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>|<style[^>]*>.*?</style>|<noscript[^>]*>.*?</noscript>`)

var tagPattern = regexp.MustCompile(`(?s)<[^>]+>`)

var spacePattern = regexp.MustCompile(`\s+`)

func normalize(body []byte) []byte {
	text := scriptPattern.ReplaceAllString(string(body), " ")
	text = tagPattern.ReplaceAllString(text, " ")
	text = strings.ToLower(spacePattern.ReplaceAllString(text, " "))
	return []byte(strings.TrimSpace(text))
}

type rankingInputs struct {
	uptime, maintenance, quality, social float64
	socialTracked                        bool
	healthyLinks                         int
	votes                                int64

	weightedVotes  float64
	hasLogo        bool
	screenshots    int64
	descriptionLen int
	hasTagline     bool
	linkTypes      int
	hasCategory    bool
}

func calculateRanking(in rankingInputs) float64 {
	completeness := 0.0
	if in.hasLogo {
		completeness += 3
	}
	completeness += math.Min(4, float64(in.screenshots)*1.5)
	switch {
	case in.descriptionLen >= 300:
		completeness += 4
	case in.descriptionLen >= 120:
		completeness += 2
	}
	if in.hasTagline {
		completeness += 1
	}
	switch {
	case in.linkTypes >= 2 && in.healthyLinks >= 2:
		completeness += 2
	case in.linkTypes >= 1:
		completeness += 1
	}
	if in.hasCategory {
		completeness += 1
	}
	community := communityScore(in.weightedVotes)
	social := in.social
	if !in.socialTracked {

		social = 30
	}
	total := in.uptime*.20 + in.maintenance*.25 + in.quality*.15 + social*.10 + completeness + community
	return math.Round(math.Min(100, total)*100) / 100
}

func rankingBreakdown(in rankingInputs) (completeness, community float64) {
	full := calculateRanking(in)
	community = communityScore(in.weightedVotes)
	social := in.social
	if !in.socialTracked {
		social = 30
	}
	completeness = math.Round((full-(in.uptime*.20+in.maintenance*.25+in.quality*.15+social*.10+community))*100) / 100
	if completeness < 0 {
		completeness = 0
	}
	return completeness, community
}

const freshAccountWindow = 24 * time.Hour

func voteWeight(votedAt, userCreatedAt time.Time) float64 {
	if votedAt.Sub(userCreatedAt) < freshAccountWindow {
		return 0.25
	}
	return 1
}

func communityScore(weightedVotes float64) float64 {
	return math.Round(math.Min(15, math.Log1p(weightedVotes)*5)*100) / 100
}

func socialPoints(available int, newContent bool, lastActivity *time.Time, now time.Time) float64 {

	score := float64(available) * 15
	if score > 45 {
		score = 45
	}
	if newContent {
		score = 100
	} else if lastActivity != nil {
		age := now.Sub(*lastActivity)
		switch {
		case age <= 7*24*time.Hour:
			score += 55
		case age <= 30*24*time.Hour:
			score += 40
		case age <= 90*24*time.Hour:
			score += 20
		}
		if score > 100 {
			score = 100
		}
	}
	return score
}

var titlePattern = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

var metaTagPattern = regexp.MustCompile(`(?is)<meta\s[^>]*>`)

var linkTagPattern = regexp.MustCompile(`(?is)<link\s[^>]*>`)

var anchorPattern = regexp.MustCompile(`(?is)<a\s[^>]*href\s*=\s*["']([^"']+)["'][^>]*>(.*?)</a>`)

var attrPattern = regexp.MustCompile(`(?is)([a-z:-]+)\s*=\s*["']([^"']*)["']`)

var htmlLangPattern = regexp.MustCompile(`(?is)<html[^>]*\slang\s*=\s*["']([^"']+)["']`)

var imgTagPattern = regexp.MustCompile(`(?is)<img\s[^>]*>`)

var nonWordPattern = regexp.MustCompile(`[^a-z0-9]+`)

var parkedPhrases = []string{"this domain is for sale", "buy this domain", "domain is parked", "parked free", "domain parking", "is parked", "sedo", "hugedomains", "dan.com", "afternic", "godaddy.com/domainsearch", "this domain may be for sale", "namecheap.com/domains", "coming soon", "under construction"}

var parkedStrongPhrase = []string{"domain is for sale", "buy this domain", "domain is parked", "this domain may be for sale", "domain parking"}

type siteAnalysis struct {
	Score        float64
	Parked       bool
	Thin         bool
	ChangelogURL string
	Checks       map[string]bool

	Images []string
}

const maxImageChecks = 8

type anchor struct {
	href string
	text string
}

func analyzeSite(body []byte, website, productName string) siteAnalysis {
	raw := string(body)
	lower := strings.ToLower(raw)
	text := strings.ToLower(string(normalize(body)))
	words := strings.Fields(text)
	checks := map[string]bool{}
	analysis := siteAnalysis{Checks: checks}

	for _, phrase := range parkedStrongPhrase {
		if strings.Contains(text, phrase) {
			analysis.Parked = true
		}
	}
	if !analysis.Parked && len(words) < 60 {
		hits := 0
		for _, phrase := range parkedPhrases {
			if strings.Contains(text, phrase) || strings.Contains(lower, phrase) {
				hits++
			}
		}
		analysis.Parked = hits >= 2
	}
	if analysis.Parked {
		return analysis
	}

	title := ""
	if match := titlePattern.FindStringSubmatch(raw); len(match) > 1 {
		title = strings.TrimSpace(strings.ToLower(match[1]))
	}
	meta := map[string]string{}
	for _, tag := range metaTagPattern.FindAllString(raw, -1) {
		attrs := parseAttrs(tag)
		key := attrs["name"]
		if key == "" {
			key = attrs["property"]
		}
		if key != "" && attrs["content"] != "" {
			meta[strings.ToLower(key)] = attrs["content"]
		}
	}
	linkRels := map[string]bool{}
	for _, tag := range linkTagPattern.FindAllString(raw, -1) {
		for _, rel := range strings.Fields(strings.ToLower(parseAttrs(tag)["rel"])) {
			linkRels[rel] = true
		}
	}

	checks["title"] = len(title) >= 3
	checks["description"] = len(strings.TrimSpace(meta["description"])) >= 40
	checks["social_image"] = meta["og:image"] != "" || meta["twitter:image"] != ""
	checks["viewport"] = meta["viewport"] != ""
	checks["favicon"] = linkRels["icon"] || linkRels["shortcut"] || linkRels["apple-touch-icon"]
	checks["canonical_or_lang"] = linkRels["canonical"] || htmlLangPattern.MatchString(raw)

	anchors := extractAnchors(raw, website)
	checks["legal"] = hasAnchor(anchors, []string{"privacy", "terms", "legal", "imprint", "impressum"}, []string{"/privacy", "/terms", "/legal", "/imprint"})
	checks["contact"] = hasAnchor(anchors, []string{"contact", "support", "help", "mailto:"}, []string{"/contact", "/support", "/help", "mailto:"})
	checks["offer"] = hasAnchor(anchors, []string{"pricing", "docs", "documentation", "download", "get started", "sign up", "signup", "start free", "try"}, []string{"/pricing", "/docs", "/documentation", "/download", "/signup", "/sign-up", "/register", "apps.apple.com", "play.google.com", "github.com"})
	changelog := findAnchor(anchors, []string{"changelog", "release notes", "what's new", "whats new", "updates", "blog", "news", "roadmap"}, []string{"/changelog", "/releases", "/release-notes", "/whats-new", "/updates", "/blog", "/news"})
	checks["changelog"] = changelog != ""
	analysis.ChangelogURL = changelog

	analysis.Images = extractImages(raw, website)

	checks["identity"] = mentionsProduct(productName, title, text)

	analysis.Thin = len(words) < 40
	checks["substance"] = len(words) >= 120 && len(words) <= 40000

	score := 0.0
	add := func(key string, points float64) {
		if checks[key] {
			score += points
		}
	}
	add("title", 8)
	add("description", 8)
	add("social_image", 8)
	add("viewport", 8)
	add("favicon", 4)
	add("canonical_or_lang", 4)
	add("legal", 10)
	add("contact", 8)
	add("offer", 10)
	add("changelog", 8)
	add("identity", 12)
	add("substance", 12)
	if analysis.Thin {
		score = score / 2
	}
	if score > 100 {
		score = 100
	}
	analysis.Score = score
	return analysis
}

func parseAttrs(tag string) map[string]string {
	attrs := map[string]string{}
	for _, match := range attrPattern.FindAllStringSubmatch(tag, -1) {
		attrs[strings.ToLower(match[1])] = strings.TrimSpace(match[2])
	}
	return attrs
}

func extractAnchors(raw, website string) []anchor {
	base, _ := url.Parse(website)
	var result []anchor
	for _, match := range anchorPattern.FindAllStringSubmatch(raw, -1) {
		href := strings.TrimSpace(match[1])
		text := strings.ToLower(strings.TrimSpace(tagPattern.ReplaceAllString(match[2], " ")))
		text = spacePattern.ReplaceAllString(text, " ")
		if strings.HasPrefix(strings.ToLower(href), "mailto:") {
			result = append(result, anchor{href: strings.ToLower(href), text: text})
			continue
		}
		if base != nil {
			if resolved, err := base.Parse(href); err == nil {
				href = resolved.String()
			}
		}
		result = append(result, anchor{href: strings.ToLower(href), text: text})
	}
	return result
}

func hasAnchor(anchors []anchor, textHints, hrefHints []string) bool {
	return findAnchor(anchors, textHints, hrefHints) != ""
}

func findAnchor(anchors []anchor, textHints, hrefHints []string) string {
	for _, a := range anchors {
		path := a.href
		if parsed, err := url.Parse(a.href); err == nil && parsed.Host != "" {
			path = parsed.Host + parsed.Path
		}
		for _, hint := range hrefHints {
			if strings.Contains(path, hint) {
				return a.href
			}
		}
		if len(a.text) > 40 {
			continue
		}
		for _, hint := range textHints {
			if strings.Contains(a.text, hint) {
				return a.href
			}
		}
	}
	return ""
}

func mentionsProduct(name, title, text string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return true
	}
	compact := nonWordPattern.ReplaceAllString(name, "")
	if compact != "" {
		if strings.Contains(nonWordPattern.ReplaceAllString(title, ""), compact) {
			return true
		}
		if strings.Contains(nonWordPattern.ReplaceAllString(text, ""), compact) {
			return true
		}
	}
	tokens := strings.Fields(nonWordPattern.ReplaceAllString(name, " "))
	for _, token := range tokens {
		if len(token) >= 4 && (strings.Contains(title, token) || strings.Contains(text, token)) {
			return true
		}
	}
	return false
}

func sameHostURL(link, website string) bool {
	a, errA := url.Parse(link)
	b, errB := url.Parse(website)
	if errA != nil || errB != nil || a.Host == "" || b.Host == "" {
		return false
	}
	trim := func(h string) string { return strings.TrimPrefix(strings.ToLower(h), "www.") }
	return trim(a.Hostname()) == trim(b.Hostname()) && (a.Scheme == "http" || a.Scheme == "https")
}

func maintenanceScore(lastActivity *time.Time, createdAt, now time.Time) float64 {
	reference := createdAt
	if lastActivity != nil && lastActivity.After(reference) {
		reference = *lastActivity
	}
	age := now.Sub(reference)
	switch {
	case age <= 7*24*time.Hour:
		return 100
	case age <= 30*24*time.Hour:
		return 85
	case age <= 90*24*time.Hour:
		return 60
	case age <= 180*24*time.Hour:
		return 35
	default:
		return 10
	}
}

func latestTime(times ...*time.Time) *time.Time {
	var latest *time.Time
	for _, t := range times {
		if t == nil {
			continue
		}
		if latest == nil || t.After(*latest) {
			value := *t
			latest = &value
		}
	}
	return latest
}

func uptimeScore(available, total int, medianMS int64, parked bool) float64 {
	if parked || total == 0 {
		return 0
	}
	score := 70 * float64(available) / float64(total)
	if available > 0 {
		switch {
		case medianMS <= 800:
			score += 30
		case medianMS <= 2000:
			score += 22
		case medianMS <= 5000:
			score += 12
		default:
			score += 4
		}
	}
	if score > 100 {
		score = 100
	}
	return score
}

func extractImages(raw, website string) []string {
	base, err := url.Parse(website)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var result []string
	for _, tag := range imgTagPattern.FindAllString(raw, -1) {
		attrs := parseAttrs(tag)
		src := attrs["src"]
		if src == "" {
			src = attrs["data-src"]
		}
		src = strings.TrimSpace(src)
		if src == "" || strings.HasPrefix(strings.ToLower(src), "data:") {
			continue
		}
		resolved, err := base.Parse(src)
		if err != nil || (resolved.Scheme != "http" && resolved.Scheme != "https") || resolved.Host == "" {
			continue
		}
		key := resolved.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, key)
	}
	return result
}

func brokenImagePenalty(checked, broken int) float64 {
	if checked < 3 || broken == 0 {
		return 0
	}
	share := float64(broken) / float64(checked)
	switch {
	case share >= 0.5:
		return 30
	case share >= 0.25:
		return 20
	default:
		return 10
	}
}

const approvedProductOrder = "products.verified DESC, products.ranking_score DESC, (SELECT COUNT(*) FROM product_votes WHERE product_votes.product_id = products.id) DESC, products.created_at DESC, products.id DESC"
