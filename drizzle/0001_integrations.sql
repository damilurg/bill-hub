CREATE TABLE IF NOT EXISTS "utility_integrations" (
	"id" text PRIMARY KEY NOT NULL,
	"owner" text NOT NULL,
	"kind" text NOT NULL,
	"config" text NOT NULL,
	"updated" text NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS "integration_owner_kind"
	ON "utility_integrations" ("owner", "kind");
