# RGO-14: JKS/PKCS12 keystores, per-cluster truststores, reload

**Estimate:** 2d · **Depends on:** RGO-01 · **Spec:** Constraints (keystores read as is), "Management API TLS" decision (option a)

## Why
k8ssandra-operator mounts Java keystores and points `REAPER_HTTP_MANAGEMENT_*` at them. The
image swap must work with no operator change.

## Scope
Package `internal/management/tlsstore`. Port the TLS parts of
`management/http/HttpManagementConnectionFactory.java` (lines ~190–440):

1. **Library choice.** Pick a small, maintained library that reads both JKS and PKCS12 (e.g.
   `github.com/pavlo-v-chernykh/keystore-go` for JKS plus `software.sslmate.com/src/go-pkcs12` for
   PKCS12). Java opens them with `KeyStore.getInstance(KeyStore.getDefaultType())`, and since
   Java 9 the default type is PKCS12 with JKS auto-detection. Support both, detected by magic bytes.
   Justify the choice in the PR.
2. **Passwords.** Find where Java gets the keystore and truststore passwords. Is there a fixed
   password, an env var, or a field next to the file? Read `getTrustManagers`, `createSslContext`,
   and the k8ssandra-operator secret layout. Reproduce exactly.
3. **Global mode.** `REAPER_HTTP_MANAGEMENT_KEYSTORE_PATH` plus
   `REAPER_HTTP_MANAGEMENT_TRUSTSTORE_PATH` give one `tls.Config` (client cert plus root CAs)
   for all clusters.
4. **Per-cluster mode.** With `REAPER_HTTP_MANAGEMENT_TRUSTSTORES_DIR`, for a node of cluster `C`,
   use `<dir>/<C>-truststore.jks` and `<dir>/<C>-keystore.jks`, falling back as Java does
   (`getTruststoreComponentPath`, component names `truststore.jks` / `keystore.jks`). Copy the
   exact naming and fallback rules, and the cluster-name normalisation if any.
5. **Reload.** Java watches the truststore, keystore, and truststores dir (`createSslWatcher`,
   `WatchService`, CREATE/DELETE/MODIFY) and rebuilds clients on change. In Go, use `fsnotify`
   (allowed: small and widely used) or a poll every 10s comparing mtime and size. A
   dependency-free poll is preferred. Note that k8s secret mounts change by symlink swap
   (`..data`), so watch the directory, not the file. Changes must reach new connections; in-flight
   requests may finish on the old config. Expose `OnChange(func())` so the connection factory
   (RGO-18) can drop cached clients.
6. Hostname verification: copy what Java does. Check whether Java disables it or the
   Management API certs are issued per pod IP. A mismatch breaks the drop-in.

## Tests
- Generate JKS and PKCS12 test stores with `keytool` (a script in `testdata/`, with the generated
  files committed). Load both. Do an mTLS handshake against an `httptest.NewUnstartedServer` that
  requires a client cert.
- Per-cluster path resolution table test.
- Reload test: replace the truststore by symlink swap. New connections use the new CA.

## Acceptance criteria
- The Go client completes mTLS against a test server with stores generated the way
  k8ssandra-operator generates them. Mirror cert-manager's keystore output; check the operator's
  `reaper` package for the format.
