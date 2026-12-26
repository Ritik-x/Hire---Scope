package classification

import "strings"

func ClassifyRole(title string) string {
	title = strings.ToLower(strings.TrimSpace(title))

	switch {
	case strings.Contains(title, "machine learning"),
		strings.Contains(title, "artificial intelligence"),
		strings.Contains(title, "ai engineer"),
		strings.Contains(title, "deep learning"):
		return "AI / Machine Learning"

	case strings.Contains(title, "data engineer"),
		strings.Contains(title, "data scientist"),
		strings.Contains(title, "analytics engineer"):
		return "Data Engineering / Science"

	case strings.Contains(title, "backend"),
		strings.Contains(title, "back-end"):
		return "Backend Engineering"

	case strings.Contains(title, "frontend"),
		strings.Contains(title, "front-end"):
		return "Frontend Engineering"

	case strings.Contains(title, "full stack"),
		strings.Contains(title, "full-stack"):
		return "Full Stack Engineering"

	case strings.Contains(title, "devops"),
		strings.Contains(title, "site reliability"),
		strings.Contains(title, "platform engineer"),
		strings.Contains(title, "cloud engineer"):
		return "DevOps / Cloud / Platform"

	case strings.Contains(title, "security engineer"),
		strings.Contains(title, "application security"):
		return "Cybersecurity"

	case strings.Contains(title, "embedded"),
		strings.Contains(title, "firmware"):
		return "Embedded Engineering"

	case strings.Contains(title, "mechanical engineer"),
		strings.Contains(title, "electrical engineer"),
		strings.Contains(title, "hardware engineer"):
		return "Hardware Engineering"

	case strings.Contains(title, "software engineer"),
		strings.Contains(title, "software developer"):
		return "Software Engineering"

	default:
		return "Other"
	}
}