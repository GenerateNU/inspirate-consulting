package main

import (
	"fmt"
	"html"
)

func wrapEmail(heading, intro, tempPassword, loginURL, footnote string) string {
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
<p style="margin:0 0 20px;font-size:15px;line-height:1.55;color:#3c4257;">%s</p>
<p style="margin:0 0 10px;font-size:14px;line-height:1.6;color:#3c4257;">
<strong style="color:#14181b;">Step 1.</strong> Copy your temporary password below.
</p>
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="margin:0 0 20px;">
<tr><td style="background-color:#f4f5f4;border-radius:8px;padding:15px;text-align:center;">
<span style="font-family:'Courier New',monospace;font-size:17px;font-weight:bold;color:#14181b;letter-spacing:1px;">%s</span>
</td></tr>
</table>
<p style="margin:0 0 20px;font-size:14px;line-height:1.6;color:#3c4257;">
<strong style="color:#14181b;">Step 2.</strong> Go to <a href="%s" style="color:#19664c;">the sign-in page</a> and paste it to log in.
</p>
<table role="presentation" cellpadding="0" cellspacing="0" style="margin:0 0 22px;">
<tr><td style="background-color:#19664c;border-radius:8px;">
<a href="%s" style="display:inline-block;padding:13px 26px;font-family:'Plus Jakarta Sans',Arial,sans-serif;font-size:14.5px;font-weight:bold;color:#ffffff;text-decoration:none;border-radius:8px;">Go to Sign In</a>
</td></tr>
</table>
<p style="margin:0;padding-top:16px;border-top:1px solid #ece5d8;font-size:12px;line-height:1.5;color:#8792a2;">%s</p>
</td></tr>
</table>
</td></tr>
</table>
</body>
</html>`, heading, intro, tempPassword, loginURL, loginURL, footnote)
}

func accountCreatedEmail(name, tempPassword, loginURL string) (string, string) {
	subject := "Welcome to Inspirate Consulting — set up your account"
	intro := fmt.Sprintf("Hi %s, your counselor created an Inspirate Consulting account for you.", html.EscapeString(name))
	footnote := "If you didn't expect this email, you can ignore it."
	return subject, wrapEmail("Welcome to Inspirate", intro, html.EscapeString(tempPassword), loginURL, footnote)
}

func passwordResetEmail(name, tempPassword, loginURL string) (string, string) {
	subject := "Your Inspirate Consulting password was reset"
	intro := fmt.Sprintf("Hi %s, your counselor reset your Inspirate Consulting password.", html.EscapeString(name))
	footnote := "If you didn't request this, contact your counselor."
	return subject, wrapEmail("Password reset", intro, html.EscapeString(tempPassword), loginURL, footnote)
}
