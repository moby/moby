// Package builtin registers the built-in logging drivers supported by
// the current platform and build configuration.
//
// Individual logging drivers can be excluded using the following build tags:
//
//   - exclude_logdriver_awslogs: Amazon CloudWatch Logs
//   - exclude_logdriver_etwlogs: Event Tracing for Windows (ETW; Windows only)
//   - exclude_logdriver_fluentd: Fluentd
//   - exclude_logdriver_gcplogs: Google Cloud Logging
//   - exclude_logdriver_gelf: Graylog Extended Log Format (GELF)
//   - exclude_logdriver_journald: systemd journal (Linux only)
//   - exclude_logdriver_splunk: Splunk HTTP Event Collector
//   - exclude_logdriver_syslog: Syslog
//
// Multiple build tags can be combined to exclude multiple logging drivers.
package builtin
