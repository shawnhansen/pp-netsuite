package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/shawnhansen/pp-netsuite/internal/config"
	"github.com/shawnhansen/pp-netsuite/internal/netsuite"
	"github.com/shawnhansen/pp-netsuite/internal/output"
	"github.com/shawnhansen/pp-netsuite/internal/safety"
)

type app struct {
	version  string
	envFiles []string
	format   string
	fields   string
	compact  bool
}

func Execute(version string) error {
	a := &app{version: version}
	root := &cobra.Command{
		Use:           "netsuite",
		Short:         "Agent-native NetSuite CLI",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringSliceVar(&a.envFiles, "env-file", nil, "env file(s) to load; defaults to .env then .env.local when present")
	root.PersistentFlags().StringVarP(&a.format, "format", "f", "auto", "output format: auto, table, json, ndjson/jsonl, csv")
	root.PersistentFlags().StringVar(&a.fields, "fields", "", "comma-separated output fields, matched case-insensitively")
	root.PersistentFlags().BoolVar(&a.compact, "compact", false, "drop bulky columns such as links and keep high-signal fields")

	root.AddCommand(a.doctorCommand())
	root.AddCommand(a.queryCommand())
	root.AddCommand(a.lintCommand())
	root.AddCommand(a.recordsCommand())
	root.AddCommand(a.tablesCommand())
	root.AddCommand(a.columnsCommand())
	root.AddCommand(a.urlCommand())
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), a.version)
			return err
		},
	})

	return root.Execute()
}

func (a *app) doctorCommand() *cobra.Command {
	var live bool
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check NetSuite configuration without printing secrets",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(config.Options{EnvFiles: a.envFiles})
			if err != nil {
				return coded(ExitConfig, err)
			}
			missing := cfg.MissingRequired()
			rows := []map[string]any{
				{"name": "NETSUITE_ACCOUNT_ID", "status": status(cfg.AccountID), "required": true},
				{"name": "NETSUITE_CONSUMER_KEY", "status": status(cfg.ConsumerKey), "required": true},
				{"name": "NETSUITE_CONSUMER_SECRET", "status": status(cfg.ConsumerSecret), "required": true},
				{"name": "NETSUITE_TOKEN_ID", "status": status(cfg.TokenID), "required": true},
				{"name": "NETSUITE_TOKEN_SECRET", "status": status(cfg.TokenSecret), "required": true},
				{"name": "NETSUITE_REST_BASE_URL", "status": status(cfg.RESTBaseURL), "required": true},
				{"name": "NETSUITE_WEB_BASE_URL", "status": status(cfg.WebBaseURL), "required": false},
			}
			resolvedFormat := output.ResolveFormat(a.format, os.Stdout)

			var liveResult map[string]any
			if live {
				if len(missing) > 0 {
					return coded(ExitConfig, fmt.Errorf("cannot run live check; missing %s", strings.Join(missing, ", ")))
				}
				started := time.Now()
				client := netsuite.New(cfg, a.version)
				rows, meta, err := client.Query(cmd.Context(), "SELECT id FROM transaction WHERE ROWNUM <= 1", netsuite.QueryOptions{Limit: 1})
				if err != nil {
					return classifyNetSuiteError(err)
				}
				liveResult = map[string]any{
					"ok":            true,
					"rows_returned": len(rows),
					"elapsed_ms":    time.Since(started).Milliseconds(),
					"has_more":      meta.HasMore,
				}
			}

			if resolvedFormat == "json" || resolvedFormat == "ndjson" {
				if err := output.WriteValue(cmd.OutOrStdout(), map[string]any{
					"loaded_env_files": cfg.LoadedEnvFiles,
					"config":           rows,
					"live":             liveResult,
				}, "json"); err != nil {
					return err
				}
			} else {
				if err := output.WriteRows(cmd.OutOrStdout(), rows, a.outputOptions(cmd)); err != nil {
					return err
				}
				if liveResult != nil {
					if _, err := fmt.Fprintln(cmd.OutOrStdout()); err != nil {
						return err
					}
					if err := output.WriteRows(cmd.OutOrStdout(), []map[string]any{liveResult}, a.outputOptions(cmd)); err != nil {
						return err
					}
				}
			}

			if len(missing) > 0 {
				return coded(ExitConfig, fmt.Errorf("missing NetSuite configuration: %s", strings.Join(missing, ", ")))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&live, "live", false, "run a one-row SuiteQL smoke query")
	return cmd
}

func (a *app) queryCommand() *cobra.Command {
	var sqlText, file string
	var useStdin, dryRun, allowPartial, withMeta bool
	var limit, offset, pageSize, timeout int
	cmd := &cobra.Command{
		Use:   "query [SQL]",
		Short: "Run a read-only SuiteQL query",
		RunE: func(cmd *cobra.Command, args []string) error {
			sql, err := readSQL(sqlText, file, useStdin, args, cmd.InOrStdin())
			if err != nil {
				return coded(ExitUsage, err)
			}
			report := safety.Check(sql)
			if dryRun {
				return output.WriteValue(cmd.OutOrStdout(), map[string]any{
					"sql":     safety.NormalizeSQL(sql),
					"safety":  report,
					"limit":   limit,
					"offset":  offset,
					"version": a.version,
				}, "json")
			}
			if !report.OK {
				return coded(ExitSafety, firstSafetyError(report))
			}
			cfg, err := a.validatedConfig()
			if err != nil {
				return err
			}
			if timeout > 0 {
				cfg.Timeout = time.Duration(timeout) * time.Second
			}
			// Multi-page pulls need a stable sort or NetSuite can return
			// duplicate/missing rows across offset windows.
			if limit > pageSize && !safety.HasOrderBy(sql) {
				fmt.Fprintln(os.Stderr, "warning: multi-page pull without ORDER BY; NetSuite may return duplicate or missing rows across pages. Add a stable ORDER BY.")
			}
			client := netsuite.New(cfg, a.version)
			rows, meta, err := client.Query(cmd.Context(), sql, netsuite.QueryOptions{
				Limit:    limit,
				Offset:   offset,
				PageSize: pageSize,
			})
			if err != nil {
				return classifyNetSuiteError(err)
			}
			// Surface truncation instead of silently returning a capped page.
			// A default-limit cap fails loud (an unattended run must not feed
			// partial data downstream); an explicit --limit is an intentional
			// cap and only warns.
			if meta.HasMore {
				if !cmd.Flags().Changed("limit") && !allowPartial {
					return coded(ExitTruncated, fmt.Errorf("result hit the default limit of %d rows and more rows exist; raise --limit, narrow the query, or pass --allow-partial", meta.Limit))
				}
				fmt.Fprintf(os.Stderr, "warning: result truncated at %d rows; more rows exist beyond --limit/--offset.\n", len(rows))
			}
			if withMeta {
				return output.WriteValue(cmd.OutOrStdout(), map[string]any{"meta": meta, "rows": rows}, output.ResolveFormat(a.format, os.Stdout))
			}
			return output.WriteRows(cmd.OutOrStdout(), rows, a.outputOptions(cmd))
		},
	}
	cmd.Flags().StringVar(&sqlText, "sql", "", "SuiteQL text")
	cmd.Flags().StringVar(&file, "file", "", "read SuiteQL from file")
	cmd.Flags().BoolVar(&useStdin, "stdin", false, "read SuiteQL from stdin")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print normalized SQL and safety report without calling NetSuite")
	cmd.Flags().BoolVar(&allowPartial, "allow-partial", false, "allow a truncated result without failing (default-limit truncation otherwise exits 6)")
	cmd.Flags().BoolVar(&withMeta, "meta", false, "wrap output as {meta, rows} so completeness is machine-readable")
	cmd.Flags().IntVar(&limit, "limit", 1000, "maximum rows to return")
	cmd.Flags().IntVar(&offset, "offset", 0, "row offset for pagination")
	cmd.Flags().IntVar(&pageSize, "page-size", 1000, "REST page size, max 1000")
	cmd.Flags().IntVar(&timeout, "timeout", 0, "per-request HTTP timeout in seconds (default 60 or NETSUITE_TIMEOUT_SECONDS)")
	return cmd
}

func (a *app) lintCommand() *cobra.Command {
	var sqlText, file string
	var useStdin bool
	cmd := &cobra.Command{
		Use:   "lint [SQL]",
		Short: "Check SuiteQL safety without calling NetSuite",
		RunE: func(cmd *cobra.Command, args []string) error {
			sql, err := readSQL(sqlText, file, useStdin, args, cmd.InOrStdin())
			if err != nil {
				return coded(ExitUsage, err)
			}
			report := safety.Check(sql)
			if err := output.WriteValue(cmd.OutOrStdout(), report, output.ResolveFormat(a.format, os.Stdout)); err != nil {
				return err
			}
			if !report.OK {
				return coded(ExitSafety, firstSafetyError(report))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&sqlText, "sql", "", "SuiteQL text")
	cmd.Flags().StringVar(&file, "file", "", "read SuiteQL from file")
	cmd.Flags().BoolVar(&useStdin, "stdin", false, "read SuiteQL from stdin")
	return cmd
}

func (a *app) tablesCommand() *cobra.Command {
	cmd := a.recordsCommand()
	cmd.Use = "tables"
	cmd.Short = "Alias for records; lists REST metadata-catalog resources"
	cmd.Aliases = nil
	return cmd
}

func (a *app) recordsCommand() *cobra.Command {
	var filter string
	var limit int
	cmd := &cobra.Command{
		Use:   "records",
		Short: "List REST record metadata resources",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := a.validatedConfig()
			if err != nil {
				return err
			}
			client := netsuite.New(cfg, a.version)
			payload, err := client.GetJSON(cmd.Context(), "record/v1/metadata-catalog", nil, "application/json")
			if err != nil {
				return classifyNetSuiteError(err)
			}
			rows := metadataCatalogRows(payload, filter, limit)
			return output.WriteRows(cmd.OutOrStdout(), rows, a.outputOptions(cmd))
		},
	}
	cmd.Flags().StringVar(&filter, "filter", "", "filter record names")
	cmd.Flags().IntVar(&limit, "limit", 100, "maximum rows to return")
	return cmd
}

var identifierPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

func (a *app) columnsCommand() *cobra.Command {
	var limit int
	var suiteql bool
	cmd := &cobra.Command{
		Use:   "columns TABLE",
		Short: "List record fields. Default: REST metadata-catalog; --suiteql: real SuiteQL column names",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := a.validatedConfig()
			if err != nil {
				return err
			}
			client := netsuite.New(cfg, a.version)
			if suiteql {
				// REST metadata-catalog field names differ from the SuiteQL
				// dialect; sample one row to get the names you can actually
				// SELECT. Only shows columns populated in that row.
				if !identifierPattern.MatchString(args[0]) {
					return coded(ExitUsage, fmt.Errorf("invalid table name: %s", args[0]))
				}
				rows, _, err := client.Query(cmd.Context(), "SELECT * FROM "+args[0]+" FETCH FIRST 1 ROW ONLY", netsuite.QueryOptions{Limit: 1})
				if err != nil {
					return classifyNetSuiteError(err)
				}
				return output.WriteRows(cmd.OutOrStdout(), suiteqlColumnRows(args[0], rows, limit), a.outputOptions(cmd))
			}
			path := "record/v1/metadata-catalog/" + args[0]
			payload, err := client.GetJSON(cmd.Context(), path, nil, "application/schema+json")
			if err != nil {
				return classifyNetSuiteError(err)
			}
			rows := schemaFieldRows(args[0], payload, limit)
			return output.WriteRows(cmd.OutOrStdout(), rows, a.outputOptions(cmd))
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 200, "maximum rows to return")
	cmd.Flags().BoolVar(&suiteql, "suiteql", false, "list real SuiteQL column names by sampling one row (only shows populated columns)")
	return cmd
}

func suiteqlColumnRows(table string, sampled []map[string]any, limit int) []map[string]any {
	if len(sampled) == 0 {
		return []map[string]any{{"record": table, "note": "table empty; no columns sampled"}}
	}
	keys := make([]string, 0, len(sampled[0]))
	for key := range sampled[0] {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	rows := make([]map[string]any, 0, len(keys))
	for _, key := range keys {
		rows = append(rows, map[string]any{"record": table, "column": key})
		if limit > 0 && len(rows) >= limit {
			break
		}
	}
	return rows
}

func (a *app) urlCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "url RECORD_TYPE ID",
		Short: "Build a NetSuite UI URL for a common record type",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(config.Options{EnvFiles: a.envFiles})
			if err != nil {
				return coded(ExitConfig, err)
			}
			url, ok := netsuite.RecordURL(cfg.WebBaseURL, args[0], args[1])
			if !ok {
				return coded(ExitUsage, fmt.Errorf("unsupported record type: %s", args[0]))
			}
			if output.ResolveFormat(a.format, os.Stdout) == "table" {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), url)
				return err
			}
			return output.WriteValue(cmd.OutOrStdout(), map[string]string{"url": url}, "json")
		},
	}
	return cmd
}

func metadataCatalogRows(payload map[string]any, filter string, limit int) []map[string]any {
	items := firstArray(payload, "items", "resources")
	rows := make([]map[string]any, 0, len(items))
	filter = strings.ToLower(strings.TrimSpace(filter))
	for _, item := range items {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name := stringifyAny(row["name"])
		if filter != "" && !strings.Contains(strings.ToLower(name), filter) {
			continue
		}
		rows = append(rows, map[string]any{
			"name": name,
		})
		if limit > 0 && len(rows) >= limit {
			break
		}
	}
	return rows
}

func schemaFieldRows(recordType string, payload map[string]any, limit int) []map[string]any {
	properties, ok := payload["properties"].(map[string]any)
	if !ok {
		return nil
	}
	rows := make([]map[string]any, 0, len(properties))
	keys := make([]string, 0, len(properties))
	for key := range properties {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		field, _ := properties[key].(map[string]any)
		row := map[string]any{
			"record": recordType,
			"field":  key,
		}
		if field != nil {
			row["type"] = stringifyAny(field["type"])
			row["title"] = stringifyAny(field["title"])
			row["description"] = stringifyAny(field["description"])
			row["readOnly"] = field["readOnly"]
		}
		rows = append(rows, row)
		if limit > 0 && len(rows) >= limit {
			break
		}
	}
	return rows
}

func firstArray(payload map[string]any, keys ...string) []any {
	for _, key := range keys {
		if values, ok := payload[key].([]any); ok {
			return values
		}
	}
	return nil
}

func stringifyAny(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprintf("%v", value)
}

func (a *app) validatedConfig() (config.Config, error) {
	cfg, err := config.Load(config.Options{EnvFiles: a.envFiles})
	if err != nil {
		return config.Config{}, coded(ExitConfig, err)
	}
	if err := cfg.Validate(); err != nil {
		return config.Config{}, coded(ExitConfig, err)
	}
	return cfg, nil
}

func (a *app) outputOptions(cmd *cobra.Command) output.Options {
	return output.Options{
		Format:  output.ResolveFormat(a.format, os.Stdout),
		Fields:  splitFields(a.fields),
		Compact: a.compact,
	}
}

func readSQL(sqlText, file string, useStdin bool, args []string, stdin io.Reader) (string, error) {
	sources := 0
	if strings.TrimSpace(sqlText) != "" {
		sources++
	}
	if strings.TrimSpace(file) != "" {
		sources++
	}
	if useStdin {
		sources++
	}
	if len(args) > 0 {
		sources++
	}
	if sources != 1 {
		return "", errors.New("provide exactly one SQL source: --sql, --file, --stdin, or positional SQL")
	}
	if sqlText != "" {
		return sqlText, nil
	}
	if file != "" {
		bytes, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		return string(bytes), nil
	}
	if useStdin {
		bytes, err := io.ReadAll(stdin)
		if err != nil {
			return "", err
		}
		return string(bytes), nil
	}
	return strings.Join(args, " "), nil
}

func splitFields(fields string) []string {
	if strings.TrimSpace(fields) == "" {
		return nil
	}
	parts := strings.Split(fields, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func status(value string) string {
	if strings.TrimSpace(value) == "" {
		return "missing"
	}
	return "set"
}

func firstSafetyError(report safety.Report) error {
	for _, finding := range report.Findings {
		if finding.Severity == "error" {
			return fmt.Errorf("unsafe SuiteQL: %s", finding.Message)
		}
	}
	return fmt.Errorf("unsafe SuiteQL")
}

func classifyNetSuiteError(err error) error {
	var apiErr netsuite.APIError
	if errors.As(err, &apiErr) {
		if apiErr.StatusCode == 401 || apiErr.StatusCode == 403 {
			return coded(ExitAuth, err)
		}
		return coded(ExitNetSuite, err)
	}
	return coded(ExitNetSuite, err)
}

func positiveInt(value string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("must be a positive integer: %s", value)
	}
	return parsed, nil
}
