package config

import "inspirate-consulting/internal/supabase"

// Config holds the entire application configuration
type Config struct {
	Application Application
	DB          DB
	Supabase    supabase.SupabaseInterface
	S3          S3
	SQS         SQS
	Gemini      Gemini
	Cloudflare  Cloudflare
	Features    Features
	Jobs        Jobs
	// TestMode=true will skip the auth middleware
	TestMode bool
}
