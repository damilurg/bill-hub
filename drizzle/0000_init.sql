CREATE TABLE IF NOT EXISTS "utility_accounts" (
	"id" text PRIMARY KEY NOT NULL,
	"owner" text NOT NULL,
	"provider" text NOT NULL,
	"account" text NOT NULL,
	"meters" text NOT NULL,
	"updated" text NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS "account_owner_provider"
	ON "utility_accounts" ("owner", "provider");

CREATE TABLE IF NOT EXISTS "utility_readings" (
	"id" text PRIMARY KEY NOT NULL,
	"owner" text NOT NULL,
	"provider" text NOT NULL,
	"account" text NOT NULL,
	"period" text NOT NULL,
	"values" text NOT NULL,
	"status" text NOT NULL,
	"detail" text NOT NULL,
	"created" text NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS "reading_owner_provider_period"
	ON "utility_readings" ("owner", "provider", "period");

CREATE TABLE IF NOT EXISTS "utility_receipts" (
	"id" text PRIMARY KEY NOT NULL,
	"owner" text NOT NULL,
	"period" text NOT NULL,
	"category" text NOT NULL,
	"title" text NOT NULL,
	"account" text NOT NULL,
	"amount" text NOT NULL,
	"paid_amount" text NOT NULL,
	"status" text NOT NULL,
	"due_date" text NOT NULL,
	"paid_date" text NOT NULL,
	"items" text NOT NULL,
	"file_name" text NOT NULL,
	"file_data" text NOT NULL,
	"payment_method" text NOT NULL DEFAULT '',
	"transaction_id" text NOT NULL DEFAULT '',
	"paid_file_name" text NOT NULL DEFAULT '',
	"paid_file_data" text NOT NULL DEFAULT '',
	"notes" text NOT NULL,
	"created" text NOT NULL,
	"updated" text NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS "receipt_owner_period_category_account"
	ON "utility_receipts" ("owner", "period", "category", "account");
