// JSON shapes of the SisMon API (field names mirror the Go json tags).

export type State = 'up' | 'down' | 'degraded' | 'unknown' | 'error';

export interface DeviceView {
  id: number;
  location_id: number;
  name: string;
  host: string;
  /** Address of the device's web page; '' = no web access. */
  web_url: string;
  kind: string;
  is_primary: boolean;
  state: State;
  pending: State | '';
  since: number;
  last_check: number | null;
  latency_ms: number | null;
  loss_pct: number | null;
  error_code: string;
  dns_warning: boolean;
}

export interface LocationView {
  id: number;
  name: string;
  address: string;
  notes: string;
  lat: number | null;
  lon: number | null;
  sort_order: number;
  state: State;
  incomplete: boolean;
  since: number;
  devices: DeviceView[];
  /** Temporarily disabled devices: not monitored, not part of the state. */
  disabled_devices?: { id: number; name: string; host: string; web_url: string; since: number; until: number | null }[];
}

export interface Health {
  last_cycle: number | null;
  late_checks: number;
  avg_check_ms: number;
  icmp_mode: string;
  errors: string[] | null;
  db_size_bytes: number;
  last_backup: number | null;
  backup_error: string;
  warning: string;
}

export interface Snapshot {
  epoch: number;
  seq: number;
  locations: LocationView[];
  health: Health;
}

export type DispatchTheme = 'dark' | 'light' | 'system';

export interface Identity {
  name: string;
  subtitle: string;
  report_title: string;
  logo_version: number;
}

export interface StateResponse extends Snapshot {
  identity: Identity;
  interval_s: number;
  dispatch_rotation_s?: number;
  dispatch_theme?: DispatchTheme;
  version: string;
  now: number;
  demo: boolean;
}

export interface Segment {
  start: number;
  end: number;
  state: State;
}

export interface Point {
  t: number;
  avg: number | null;
  min: number | null;
  max: number | null;
  loss_pct: number | null;
}

export interface Durations {
  up: number;
  down: number;
  degraded: number;
  unknown: number;
  error: number;
}

export interface DeviceRow {
  id: number;
  location_id: number;
  location: string;
  name: string;
  host: string;
  kind: string;
  is_primary: boolean;
  archived: boolean;
  durations: Durations;
  availability: number | null;
  coverage: number | null;
  latency_ms: number | null;
  loss_pct: number | null;
  incidents: number;
  mttr_s: number | null;
}

export interface LocationRow {
  id: number;
  name: string;
  archived: boolean;
  durations: Durations;
  availability: number | null;
  coverage: number | null;
  /** Unavailable periods overlapping the report period. */
  outages: number;
  /** State timeline within the report period. */
  segments: Segment[];
}

export interface OutageRow {
  location_id: number;
  location: string;
  state: 'down' | 'degraded';
  /** Real limits, also when outside the report period; end null = ongoing. */
  start: number;
  end: number | null;
  duration_s: number;
  /** Devices that were down: the primary ones (down) or secondary ones (degraded). */
  devices: { id: number; name: string; host: string; is_primary: boolean }[];
}

export interface IncidentRow {
  id: number;
  device_id: number;
  location_id: number;
  location: string;
  device: string;
  observed_at: number;
  ended_at: number | null;
  reason: string;
  reason_text: string;
  duration_s: number;
}

export interface Report {
  from: number;
  to: number;
  devices: DeviceRow[];
  locations: LocationRow[];
  incidents: IncidentRow[];
  /** Newest first; may be truncated for display (see outages_total). */
  outages: OutageRow[];
  outages_total: number;
}

export interface Report24 {
  from: number;
  to: number;
  locations: number;
  affected_now: number;
  /** Locații indisponibile acum, cele mai vechi căderi primele. */
  current: {
    location_id: number;
    location: string;
    since: number;
    devices: { id: number; name: string; error_code: string; since: number }[];
  }[];
  incidents: IncidentRow[];
  minor_incidents: IncidentRow[];
}

export interface ArchivedLocation {
  id: number;
  name: string;
  archived_at: number;
  devices: number;
}

export interface CatalogLocation {
  id: number;
  name: string;
  archived: boolean;
  devices: { id: number; name: string; host: string; kind: string; is_primary: boolean; archived: boolean }[];
}

export interface Settings {
  interval_s: number;
  packets: number;
  timeout_s: number;
  failures: number;
  recoveries: number;
  stale_s: number;
  incidents_for: 'all' | 'primary';
  prefer_ipv4: boolean;
  backup_hour: number;
  backup_secondary_dir: string;
  dispatch_rotation_s: number;
  dispatch_theme: DispatchTheme;
}

export interface Overrides {
  interval_s?: number;
  failures?: number;
  recoveries?: number;
}

export interface AdminDevice {
  id: number;
  location_id: number;
  rev: number;
  name: string;
  host: string;
  kind: string;
  is_primary: boolean;
  sort_order: number;
  overrides: Overrides;
  disabled: boolean;
  disabled_at: number | null;
  disabled_until: number | null;
  web_scheme: WebScheme;
  web_port: number | null;
}

export interface AdminLocation {
  id: number;
  name: string;
  address: string;
  notes: string;
  lat: number | null;
  lon: number | null;
  sort_order: number;
  devices: AdminDevice[];
}

export type WebScheme = '' | 'http' | 'https';

export interface DeviceInput {
  id?: number;
  name: string;
  host: string;
  kind: string;
  is_primary: boolean;
  overrides: Overrides;
  /** Not monitored while true; `disabled_until` (ms) re-enables it automatically. */
  disabled: boolean;
  disabled_until: number | null;
  /** The IP becomes a link to web_scheme://host[:web_port]; '' = off. */
  web_scheme: WebScheme;
  web_port: number | null;
}

export interface LocationInput {
  name: string;
  address: string;
  notes: string;
  lat: number | null;
  lon: number | null;
  devices: DeviceInput[];
}

export interface BackupInfo {
  name: string;
  kind: string;
  created: number;
  size_bytes: number;
}

export interface AuditEntry {
  id: number;
  ts: number;
  action: string;
  entity: string;
  entity_id: number | null;
  details: string;
}

export interface SessionInfo {
  authenticated: boolean;
  configured: boolean;
  setup_allowed: boolean;
  tls: boolean;
  csrf?: string;
}

export interface TestResult {
  ok: boolean;
  sent: number;
  received: number;
  latency_ms: number | null;
  code: string;
  message: string;
}

export interface ImportCellError {
  column: string;
  message: string;
}

export interface ImportRow {
  line: number;
  values: Record<string, string>;
  errors: ImportCellError[];
}

export interface ImportPreview {
  format: string;
  encoding: string;
  separator: string;
  rows: ImportRow[];
  locations: number;
  devices: number;
  error_count: number;
  valid: boolean;
}
