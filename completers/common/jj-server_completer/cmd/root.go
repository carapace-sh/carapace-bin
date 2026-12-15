package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jj-server",
	Short: "JJ Server",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().Bool("allow-unauthenticated", false, "Allow binding to a non-loopback `--host` or `--metrics-listen` without authentication (for example behind Cloud Run IAM, Identity-Aware Proxy, or an isolated container network)")
	rootCmd.Flags().Bool("auth-enforce-actor-repo-suffix", false, "Restrict OIDC actor JWT repository-scoped mutations (`RegisterRepository`, `DeleteRepository`, op-heads/ops/views, workspaces) to `<alnum>_<atespace>_<actorName>` repositories matching the actor's required `atespace` and `actorName` claims. This only confines OIDC actor tokens and does not protect an actor's repository from other authenticated identities (OIDC tokens without the `actor.ate.dev` claim, Kubernetes ServiceAccount tokens, or static Bearer tokens can still modify or delete it). Content-addressed project object writes (`WriteCommit`, `WriteTree`, `WriteFile`, `WriteFileStream`, `WriteSymlink`) and reads remain shared across agents in the same project for deduplication (per-project and per-repository RBAC is planned for M2)")
	rootCmd.Flags().StringSlice("auth-k8s-allowed-service-accounts", nil, "Optional comma-separated allowlist of Kubernetes ServiceAccounts (`<namespace>/<name>` or `system:serviceaccount:<namespace>:<name>`) permitted via `TokenReview` (omit to allow any authenticated ServiceAccount; empty or blank values fail closed)")
	rootCmd.Flags().String("auth-k8s-ca-cert", "", "Optional PEM CA certificate bundle for TLS verification against the Kubernetes API server")
	rootCmd.Flags().String("auth-k8s-sa-token-file", "", "Optional path to projected ServiceAccount token used to authenticate `TokenReview` requests")
	rootCmd.Flags().String("auth-k8s-tokenreview-aud", "", "Required deployment-private audience passed to Kubernetes `TokenReview` when `--auth-k8s-tokenreview-url` is set (e.g. `jj-server`); fail-closed so default cluster-wide ServiceAccount tokens cannot authenticate to JJ Server")
	rootCmd.Flags().String("auth-k8s-tokenreview-url", "", "Optional Kubernetes API server URL (or full `tokenreviews` URL) for ServiceAccount `TokenReview` authentication (requires `--auth-k8s-tokenreview-aud`)")
	rootCmd.Flags().String("auth-oidc-audience", "", "Required deployment-private audience (`aud` claim) when `--auth-oidc-issuer` is set (e.g. `jj-server`). Must be scoped to this deployment because Milestone 1 grants coarse-grained repository access to any token verified for this issuer and audience")
	rootCmd.Flags().String("auth-oidc-ca-cert", "", "Optional PEM CA certificate bundle for TLS verification against the OIDC issuer/JWKS")
	rootCmd.Flags().String("auth-oidc-issuer", "", "Optional OIDC issuer URL for JWT authentication (e.g. `https://idp.ate-system.svc`). In Milestone 1, any token passing issuer, signature, and audience checks grants coarse-grained repository access, so the issuer and audience MUST be private to this deployment (do not use a public multi-tenant issuer with a shared audience)")
	rootCmd.Flags().String("auth-oidc-jwks-uri", "", "Optional explicit JWKS URI override (otherwise discovered via `<issuer>/.well-known/openid-configuration`)")
	rootCmd.Flags().StringSlice("auth-token", nil, "Optional Bearer token(s) required on gRPC requests (comma-separated; health checks stay open)")
	rootCmd.Flags().String("auth-token-file", "", "Path to a file containing Bearer token(s) (newline- or comma-separated)")
	rootCmd.Flags().String("blob-cache-bytes", "", "Optional exact byte-level override for the opt-in cross-request LRU blob cache (`0` disables caching; cannot be combined with a non-zero --blob-cache-mb)")
	rootCmd.Flags().String("blob-cache-mb", "0", "Opt-in cross-request read-through LRU blob cache size in MiB (`0` disables cross-request blob caching by default; opt in for single-tenant runs). Setting a non-zero size wraps the blob store in ReplicatedBlobStore")
	rootCmd.Flags().String("blob-location-id", "", "Optional logical location URI override for local blob store (e.g. gs://region-a)")
	rootCmd.Flags().String("blob-path", "", "Root directory for local content-addressed blob storage")
	rootCmd.Flags().String("blob-store", "", "Blob storage backend type (auto-detected from --gcs-bucket, --s3-bucket, --blob-path, and --store-type if omitted; required with --store-type=spanner or --store-type=postgres unless --gcs-bucket, --s3-bucket, or --blob-path is set)")
	rootCmd.Flags().String("commit-token-secret", "", "Optional shared HMAC-SHA256 secret (>= 16 bytes) for verifying `jjscs1.*` commit-scoped read-only tokens presented via `x-jj-server-commit-token` or `Authorization: Bearer`")
	rootCmd.Flags().String("commit-token-secret-file", "", "Optional file containing the HMAC-SHA256 secret for `jjscs1.*` commit-scoped read-only tokens (used when `--commit-token-secret` is unset)")
	rootCmd.Flags().String("commit-token-ttl-secs", "1800", "Default TTL in seconds for minted `jjscs1.*` commit-scoped tokens (1..=86400)")
	rootCmd.Flags().String("default-rpc-timeout-secs", "60", "Default server-side deadline in seconds for unary gRPC RPCs when the client does not supply a shorter `grpc-timeout` (`0` disables the server default)")
	rootCmd.Flags().String("default-stream-rpc-timeout-secs", "600", "Default server-side deadline in seconds for streaming gRPC RPCs (`ReadFile` and `WriteFileStream`) when the client does not supply a shorter `grpc-timeout` (`0` disables the server default)")
	rootCmd.Flags().Bool("gcs-async-write-fanout", false, "Best-effort asynchronous copy of uploaded blobs to configured peer buckets in the background. Writes are acknowledged once persisted to the primary bucket; background copies share a bounded task pool, are dropped with a warning when saturated, are not retried on failure, and are not persisted across server restarts")
	rootCmd.Flags().String("gcs-bucket", "", "Primary Google Cloud Storage bucket (`my-bucket` or `gs://my-bucket`)")
	rootCmd.Flags().String("gcs-endpoint", "", "Optional Cloud Storage endpoint override (e.g. local emulator or VPC-SC endpoint)")
	rootCmd.Flags().StringSlice("gcs-peer-buckets", nil, "Optional comma-separated peer Cloud Storage buckets (`gs://peer` or `gs://peer=http://endpoint`)")
	rootCmd.Flags().String("gcs-replication-retry-ms", "0", "Retry window in milliseconds for metadata-confirmed blobs that no blob store returns yet (0 disables). Cloud Storage provides read-after-write consistency within a bucket, and peer fallback covers lag between buckets, so only object stores without read-after-write consistency need this")
	rootCmd.Flags().String("grpc-max-message-bytes", "67108864", "Maximum gRPC message size in bytes (1 MiB to 512 MiB; default 64 MiB). Large unary payloads buffer in server RAM outside the streaming memory/spill budget, so raise this with care (for example `268435456` for 256 MiB). Unary `WriteFile` remains capped at the per-file blob limit (up to 512 MiB)")
	rootCmd.Flags().BoolP("help", "h", false, "Print help")
	rootCmd.Flags().String("host", "127.0.0.1", "Host interface to bind to")
	rootCmd.Flags().String("inline-blob-threshold-bytes", "0", "Maximum blob size in bytes stored inline inside MetadataStore (0 disables inlining; max 4 MiB)")
	rootCmd.Flags().StringSlice("local-peer-blob-dirs", nil, "Optional peer local blob directories formatted as `<location_uri>=<dir_path>`")
	rootCmd.Flags().String("max-file-mb", "512", "Largest file in MiB (1 to 512) the server accepts through `WriteFile`, `WriteFileStream`, `WriteFiles` or `BatchWrite`; larger files fail with `RESOURCE_EXHAUSTED`. The blob store's own cap applies when it is lower")
	rootCmd.Flags().String("metrics-listen", "", "Optional HTTP/h2c listen address for unauthenticated observability endpoints (`/healthz`, `/readyz`, `/statz`, `/perfz`, `/metrics`, plus loopback-only `POST /perfz/reset`) and authenticated `jj_server.v1.Admin` gRPC (64 KiB HTTP/2 header limit matching the main gRPC port; non-loopback binds fail closed without auth unless `--allow-unauthenticated`), e.g. `127.0.0.1:9090` (disabled when unset or blank)")
	rootCmd.Flags().Bool("migrate-only", false, "Apply metadata store schema migrations idempotently and exit 0 without binding gRPC/HTTP listeners, preparing `--spill-dir`, or connecting to a blob store (for Kubernetes migration Jobs)")
	rootCmd.Flags().StringP("port", "p", "8080", "Port to listen on (use 0 for ephemeral port assignment)")
	rootCmd.Flags().String("postgres-auto-migrate", "true", "Automatically apply `postgres_schema.sql` idempotently on startup (default: true)")
	rootCmd.Flags().String("postgres-ca-cert", "", "Optional PEM CA certificate bundle for PostgreSQL TLS verification (overrides `sslrootcert`; enforces TLS `verify-full` by default unless overridden by `sslmode=verify-ca` or `require`, and rejects `sslmode=disable`, `sslmode=prefer`, and Unix-domain socket hosts)")
	rootCmd.Flags().String("postgres-max-conns", "40", "Maximum PostgreSQL connection pool size")
	rootCmd.Flags().String("postgres-url", "", "PostgreSQL connection URL (prefer `POSTGRES_URL` or fallback `DATABASE_URL` environment variables when embedding passwords; passing credentials on `--postgres-url` exposes them in process listings)")
	rootCmd.Flags().String("project-sa-allowlist", "", "Optional per-project Kubernetes ServiceAccount allowlist (`<project>=<sa1>,<sa2>;...`, where `<project>` may be `*` and `<sa>` is `system:serviceaccount:<ns>:<name>` or `<ns>/<name>`). When unset, per-project SA filtering is disabled")
	rootCmd.Flags().StringSlice("reconcile-bypass-repos", nil, "Optional comma-separated repository IDs whose server-side op-head reconciliation is bypassed (`ReconcileOpHeads` returns `client_resolution_required = true` with active heads on divergence, while `UpdateOpHeads` and `PublishOperation` remain enabled so CLI reads and off-server recovery stay available). Static overrides match by `repo_id` (deleting and recreating a repo with the same `repo_id` inherits the override until restart). Applied at startup; live reload / runtime toggling is planned for a follow-up")
	rootCmd.Flags().StringSlice("reconcile-quarantine-repos", nil, "Optional comma-separated repository IDs placed in quarantine (`ReconcileOpHeads`, `UpdateOpHeads`, and `PublishOperation` fail closed with non-retryable `FAILED_PRECONDITION` to halt merge storms and block new divergent heads). Intentionally causes a full `jj` client outage for that repo (including read commands such as `jj log` and `jj st`, while raw `GetOpHeads` remains unaffected); use `--reconcile-bypass-repos` when CLI reads or recovery must stay available. Static overrides match by `repo_id` (deleting and recreating a repo with the same `repo_id` inherits the override until restart). Applied at startup; live reload / runtime toggling is planned for a follow-up")
	rootCmd.Flags().String("s3-access-key", "", "S3 access key ID (falls back to `AWS_ACCESS_KEY_ID`). To avoid leaking secrets via process argv listings, the paired S3 secret access key and optional temporary session token are read exclusively from environment variables (`S3_SECRET_ACCESS_KEY` / `AWS_SECRET_ACCESS_KEY` and `S3_SESSION_TOKEN` / `AWS_SESSION_TOKEN`) rather than CLI flags")
	rootCmd.Flags().String("s3-auto-create-bucket", "", "Automatically create missing S3 bucket via `HEAD`/`PUT` on startup (defaults to true for `http://` endpoints)")
	rootCmd.Flags().String("s3-bucket", "", "Primary S3-compatible bucket (`my-bucket` or `s3://my-bucket`)")
	rootCmd.Flags().String("s3-endpoint", "", "Optional S3-compatible endpoint override (e.g. `http://127.0.0.1:9000` for MinIO or R2/B2). When `--s3-location-id` is omitted in a multi-site deployment sharing a metadata store, each site's custom endpoint URL must be globally unique (do not reuse an internal hostname like `http://minio:9000` across distinct sites without setting `--s3-location-id`)")
	rootCmd.Flags().String("s3-location-id", "", "Optional logical location ID override for the primary S3 blob store (e.g. `s3://site-a/jj-blobs`). Defaults to `s3://<bucket>` for standard AWS S3 or `s3://<authority>[<base_path>]/<bucket>` when `--s3-endpoint` is set. Required when multiple sites share a metadata store and reach distinct S3-compatible clusters under the same endpoint URL (such as `http://minio:9000`); otherwise `--s3-endpoint` must be globally unique per site")
	rootCmd.Flags().String("s3-path-style", "", "Force S3 path-style addressing (`/<bucket>/<key>`); defaults to true when `--s3-endpoint` is set")
	rootCmd.Flags().StringSlice("s3-peer-buckets", nil, "Optional comma-separated peer S3 buckets (`s3://peer`, `s3://peer:region`, `s3://peer[:region]=http://endpoint`, or `<location_id>=s3://peer[:region]=http://endpoint`)")
	rootCmd.Flags().String("s3-region", "", "AWS SigV4 signing region for S3-compatible object storage (falls back to `AWS_REGION`, `AWS_DEFAULT_REGION`, then `us-east-1`)")
	rootCmd.Flags().String("server-project-cache-entries", "0", "Opt-in capacity for the cross-request project/repository registration cache (single-replica only; must stay `0` on multi-replica deployments so replicas never serve stale deleted or re-registered repository bindings)")
	rootCmd.Flags().String("spanner-admin-endpoint", "", "Optional Spanner HTTP/REST admin endpoint override for DDL auto-migration")
	rootCmd.Flags().Bool("spanner-auto-migrate", false, "Automatically create missing Spanner database and apply spanner_schema.sql on startup")
	rootCmd.Flags().String("spanner-database", "", "Cloud Spanner database resource path (projects/<p>/instances/<i>/databases/<d>)")
	rootCmd.Flags().String("spanner-db", "", "Cloud Spanner database resource path (projects/<p>/instances/<i>/databases/<d>)")
	rootCmd.Flags().Bool("spanner-emulator", false, "Target a local Cloud Spanner Emulator (allows plaintext endpoints and HTTP/1.0 REST DDL administration without setting SPANNER_EMULATOR_HOST)")
	rootCmd.Flags().String("spanner-endpoint", "", "Optional Spanner gRPC endpoint override (e.g. Spanner Omni or custom emulator URL)")
	rootCmd.Flags().Bool("spanner-omni", false, "Connect to a containerized Spanner Omni endpoint instead of managed Cloud Spanner")
	rootCmd.Flags().String("spanner-omni-ca-cert", "", "Path to custom Root CA PEM file for Spanner Omni TLS verification")
	rootCmd.Flags().String("spanner-omni-client-cert", "", "Path to client certificate PEM file for Spanner Omni mTLS authentication")
	rootCmd.Flags().String("spanner-omni-client-key", "", "Path to client private key PEM file for Spanner Omni mTLS authentication")
	rootCmd.Flags().String("spill-dir", "", "Optional directory for temporary `WriteFileStream` upload spill files and large-blob async write fan-out staging files (defaults to the OS temp directory when unset)")
	rootCmd.Flags().String("sqlite-path", "", "Path to SQLite database file (defaults to ~/.jj-server/jj_server.db)")
	rootCmd.Flags().String("store-type", "memory", "Metadata storage backend type")
	rootCmd.Flags().String("stream-memory-budget-mb", "256", "Memory budget in MiB (at least 1) shared by all `WriteFileStream` uploads staged in RAM (up to the 4 MiB spill threshold each); an upload that does not fit spills to disk. Spilled uploads larger than the budget are not stored inline. The in-memory blob store keeps its own fixed 256 MiB budget for storing spilled uploads")
	rootCmd.Flags().String("stream-spill-budget-mb", "1024", "Disk budget in MiB for temporary files spilled by `WriteFileStream` uploads (`0` rejects all disk spills). Also applied as a separate budget for background async write fan-out staging so foreground uploads stay isolated from fan-out, meaning peak `--spill-dir` usage can reach up to 2x this value when async write fan-out is enabled")
	rootCmd.Flags().String("workspaces-index-dir", "", "Deprecated no-op: thin-client (`jj_server.v1.Workspaces`) now uses `MetadataStore`-backed `ServerIndexStore` instead of a replica-local on-disk index directory. Accepted for backwards compatibility and ignored")
	rootCmd.Flags().String("workspaces-repo-cache-entries", "0", "Opt-in capacity of the per-caller single-head `ReadonlyRepo` LRU cache in `jj_server.v1.Workspaces` (default `0`, keeping server caches per-request by default)")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"auth-k8s-ca-cert":         carapace.ActionFiles(),
		"auth-k8s-sa-token-file":   carapace.ActionFiles(),
		"auth-oidc-ca-cert":        carapace.ActionFiles(),
		"auth-token-file":          carapace.ActionFiles(),
		"blob-path":                carapace.ActionDirectories(),
		"blob-store":               carapace.ActionValues("gcs", "local", "memory", "s3"),
		"commit-token-secret-file": carapace.ActionFiles(),
		"postgres-ca-cert":         carapace.ActionFiles(),
		"spanner-omni-ca-cert":     carapace.ActionFiles(),
		"spanner-omni-client-cert": carapace.ActionFiles(),
		"spanner-omni-client-key":  carapace.ActionFiles(),
		"spill-dir":                carapace.ActionDirectories(),
		"sqlite-path":              carapace.ActionFiles(),
		"store-type":               carapace.ActionValues("memory", "postgres", "spanner", "sqlite"),
		"workspaces-index-dir":     carapace.ActionDirectories(),
	})
}
