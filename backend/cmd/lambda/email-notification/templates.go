package main

import (
	"fmt"
	"html"
	"math"
	"time"

	"inspirate-consulting/internal/models"
)

// same card shell as account-email's hero+body thing - copied over by hand
// since these two lambdas can't share a package
func wrapNotificationEmail(heading, bodyContent string) string {
	return fmt.Sprintf(`<!doctype html>
<html>
<head>
<meta charset="utf-8">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Plus+Jakarta+Sans:wght@700&family=Host+Grotesk:wght@400;500&display=swap" rel="stylesheet">
</head>
<body style="margin:0;padding:0;background-color:#fbfaf7;font-family:'Host Grotesk',Arial,sans-serif;">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background-color:#fbfaf7;padding:32px 16px;">
<tr><td align="center">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:480px;background-color:#ffffff;border-radius:12px;overflow:hidden;">
<tr><td style="background-color:#0e3e2f;padding:26px 32px 30px;">
<span style="font-family:'Plus Jakarta Sans',Arial,sans-serif;font-size:18px;font-weight:bold;letter-spacing:0.01em;">
<span style="color:#a9d4c3;">[</span><span style="color:#f2fbf7;">inspirate</span><span style="color:#a9d4c3;">]</span>
</span>
<h1 style="margin:16px 0 0;font-family:'Plus Jakarta Sans',Arial,sans-serif;font-size:20px;font-weight:bold;color:#f2fbf7;">%s</h1>
</td></tr>
<tr><td style="padding:28px 32px;">
%s
</td></tr>
</table>
</td></tr>
</table>
</body>
</html>`, heading, bodyContent)
}

// same pale-bg/dark-text formula for all three so they feel like one
// family - calm yellow, the app's real danger red for overdue, and the same
// lightest-green/dark-green combo status-badge.tsx already uses for
// "completed"
func badgeHTML(bgColor, textColor, label string) string {
	return fmt.Sprintf(`<span style="display:inline-block;font-family:'Plus Jakarta Sans',Arial,sans-serif;font-size:11.5px;font-weight:bold;letter-spacing:0.03em;padding:5px 11px;border-radius:999px;background-color:%s;color:%s;">%s</span>`, bgColor, textColor, html.EscapeString(label))
}

func ctaButton(loginURL string) string {
	return fmt.Sprintf(`<table role="presentation" cellpadding="0" cellspacing="0" style="margin:18px 0 0;">
<tr><td style="background-color:#19664c;border-radius:8px;">
<a href="%s" style="display:inline-block;padding:13px 26px;font-family:'Plus Jakarta Sans',Arial,sans-serif;font-size:14.5px;font-weight:bold;color:#ffffff;text-decoration:none;border-radius:8px;">Go to Sign In</a>
</td></tr>
</table>`, loginURL)
}

func footnoteHTML(text string) string {
	return fmt.Sprintf(`<p style="margin:16px 0 0;padding-top:16px;border-top:1px solid #ece5d8;font-size:12px;line-height:1.5;color:#8792a2;">%s</p>`, html.EscapeString(text))
}

// rounds up so "due in a few hours" reads as "due today" instead of
// "due in 0 days"
func daysUntil(t time.Time) int {
	return int(math.Ceil(time.Until(t).Hours() / 24))
}

func daysSince(t time.Time) int {
	return int(math.Ceil(time.Since(t).Hours() / 24))
}

func dueSoonLabel(days int) string {
	switch {
	case days <= 0:
		return "Due today"
	case days == 1:
		return "Due tomorrow"
	default:
		return fmt.Sprintf("Due in %d days", days)
	}
}

func overdueLabel(days int) string {
	if days <= 1 {
		return "Overdue"
	}
	return fmt.Sprintf("%d days overdue", days)
}

func upcomingEmail(n models.QueueEmailNotificationRequestBody, loginURL string) (string, string) {
	subject := fmt.Sprintf("Inspirate Consulting Upcoming Deadline: %s", n.TaskName)
	taskName := html.EscapeString(n.TaskName)
	body := fmt.Sprintf(`%s
<p style="margin:12px 0 4px;font-family:'Plus Jakarta Sans',Arial,sans-serif;font-size:16px;font-weight:bold;color:#14181b;">%s</p>
<p style="margin:0 0 4px;font-size:13.5px;color:#76736d;">Due %s</p>
%s
%s`,
		badgeHTML("#f8efe4", "#786246", dueSoonLabel(daysUntil(n.DueDate))),
		taskName,
		n.DueDate.Format("Monday, January 2"),
		ctaButton(loginURL),
		footnoteHTML("You're getting this because you have a task due soon in Inspirate Consulting."),
	)
	return subject, wrapNotificationEmail("Upcoming deadline", body)
}

func overdueEmail(n models.QueueEmailNotificationRequestBody, loginURL string) (string, string) {
	subject := fmt.Sprintf("Inspirate Consulting Task Overdue: %s", n.TaskName)
	taskName := html.EscapeString(n.TaskName)
	body := fmt.Sprintf(`%s
<p style="margin:12px 0 4px;font-family:'Plus Jakarta Sans',Arial,sans-serif;font-size:16px;font-weight:bold;color:#14181b;">%s</p>
<p style="margin:0 0 4px;font-size:13.5px;color:#76736d;">Was due %s</p>
%s
%s`,
		badgeHTML("#fbe7e5", "#a6261f", overdueLabel(daysSince(n.DueDate))),
		taskName,
		n.DueDate.Format("Monday, January 2"),
		ctaButton(loginURL),
		footnoteHTML("You're getting this because a task in Inspirate Consulting is overdue."),
	)
	return subject, wrapNotificationEmail("Task overdue", body)
}

func reviewCompletedEmail(n models.QueueEmailNotificationRequestBody, loginURL string) (string, string) {
	subject := "Inspirate Consulting: Your essay review is complete"
	feedback := ""
	if n.Feedback != "" {
		feedback = fmt.Sprintf(`<div style="margin:0 0 4px;background-color:#f4f5f4;border-left:3px solid #19664c;border-radius:0 8px 8px 0;padding:14px 16px;font-size:14px;line-height:1.55;color:#3c4257;font-style:italic;">&ldquo;%s&rdquo;</div>`, html.EscapeString(n.Feedback))
	}
	body := fmt.Sprintf(`%s
<p style="margin:12px 0 14px;font-size:15px;line-height:1.55;color:#3c4257;">Your counselor has completed their review of your essay.</p>
%s
%s
%s`,
		badgeHTML("#e6f5ef", "#19664c", "Reviewed"),
		feedback,
		ctaButton(loginURL),
		footnoteHTML("You're getting this because a counselor reviewed one of your essays."),
	)
	return subject, wrapNotificationEmail("Review completed", body)
}
