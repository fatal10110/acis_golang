# Logs, Metrics, And Failure Modes

Both `cmd/loginserver` and `cmd/gameserver` read the shipped `logging.properties` and write
structured logs. Each can also serve a metrics endpoint. Commands below run from the repository
root and use the startup flags from [run-servers.md](run-servers.md).

## Log Files

Every log path in `logging.properties` is resolved against `-log-root` (default `.`). `%g` is the
rotation generation and `%u` is always `0`. With the shipped file and `-log-root log/gameserver`:

| Sink | `logging.properties` key prefix | File | What it records |
|------|---------------------------------|------|-----------------|
| console | `java.util.logging.FileHandler` | `log/gameserver/log/console/console_0.txt` | every process event at or above `FileHandler.level` |
| error | `net.sf.l2j.commons.logging.handler.ErrorLogHandler` | `log/gameserver/log/error/error_0.txt` | process events at or above `ErrorLogHandler.level` that carry an `error` field. This is the Go form of Java's `ErrorFilter`, which keeps records with a throwable. |
| chat | `...ChatLogHandler` | `log/gameserver/log/chat/chat_0.txt` | chat lines, only when `server.properties` `LogChat = True` |
| gmaudit | `...GMAuditLogHandler` | `log/gameserver/log/gmaudit/gmaudit_0.txt` | admin commands, only when `server.properties` `GMAudit = True` |
| item | `...ItemLogHandler` | `log/gameserver/log/item/item_0.txt` | one record per add, change or removal of a non-stackable item in a player's or pet's inventory, only when `server.properties` `LogItems = True` |

Process events at or above `java.util.logging.ConsoleHandler.level` also go to stderr. The
loginserver opens the same five files under its own `-log-root`. Only its console and error files
receive events.

**Give each process its own `-log-root`.** The shipped file sets `.append = true` only for the
chat, gmaudit and item handlers. Each boot truncates generation 0 of the console and error files,
and appends to the other three. Two processes sharing a root wipe each other's console and error
files, and they both append to and rotate the chat, gmaudit and item files, each process using its
own size counter.

Rotation follows the JUL file handler. Once generation 0 reaches `<prefix>.limit` bytes, the files
shift up one generation, the oldest (`<prefix>.count - 1`) is dropped, and a new generation 0
starts. `limit = 0` (or no key) never rotates. `<prefix>.append = true` keeps generation 0 across
restarts instead of truncating it.

## Log Format

Every sink writes one JSON object per line. This is a Go-specific simplification: Java's
`ConsoleLogFormatter`/`FileLogFormatter` write `[date] LEVEL message` text. The files, levels,
rotation keys and routing are unchanged. Fixed fields:

| Field | Value |
|-------|-------|
| `time` | RFC 3339 timestamp, second precision, local zone |
| `level` | `trace`, `debug`, `info`, `warn` or `error` |
| `msg` | the event message |
| `error` | the error text, when the event has one (these events also reach the error file) |

All other fields are typed event context, such as `addr`, `account`, `key` or `port`. For example:

```bash
jq -c 'select(.level == "warn" or .level == "error")' log/gameserver/log/console/console_0.txt
jq -r '"\(.time) \(.msg) \(.error)"' log/gameserver/log/error/error_0.txt
```

Java level names map to Go levels as follows. A name outside this table fails boot.

| `logging.properties` | Go level |
|----------------------|----------|
| `ALL`, `FINEST`, `FINER` | `trace` |
| `FINE`, `CONFIG` | `debug` |
| `INFO` | `info` |
| `WARNING` | `warn` |
| `SEVERE` | `error` |
| `OFF` | disabled |

`.level` is the floor for every sink. Each handler's `.level` can raise its own sink above that
floor, but never lower it below `.level`.

The Go logger reads only the level, pattern, limit, count and append keys above. It accepts the
`handlers`, `*.useParentHandlers`, `*.formatter`, `*.filter`, `net.sf.l2j.gameserver.level` and
`net.sf.l2j.loginserver.level` keys from the shipped file without error, but the Go sink routing
is fixed and they change nothing. Any other key is ignored. At boot the server logs it once as a
`warn` event with message `logging.properties keys not supported; ignored` and a `keys` array.
The shipped file produces no such event.

An item record's `msg` is the change, `ADDED`, `MODIFIED` or `REMOVED`, and it carries `owner`
(the character's name; for a pet's inventory, the name of the character it was called out for),
`owner_id` (the character's object id; for a pet's inventory, the owner's), `item` (the template name),
`object_id`, `item_id`, `location` (the `items.loc` spelling after the change, `VOID` for a drop),
`count` and `enchant`. Equipping or unequipping is `MODIFIED`, and so is each worn item put back on
the paperdoll at login. Stackable items are never recorded.

## Metrics Endpoint

`-debug-addr host:port` serves `expvar` at `/debug/vars` and `net/http/pprof` under
`/debug/pprof/`. The variables and the loopback-only rule are listed under
[Debug Endpoints](run-servers.md#debug-endpoints); the same listener serves the
[IP Ban API](run-servers.md#ip-ban-api). Besides `connections`, `players-online`,
`tickers` and, on the gameserver, `persist`, Go's `expvar` always publishes `cmdline` and
`memstats` (`runtime.MemStats`).

```bash
curl -s http://127.0.0.1:6060/debug/vars | jq '{connections, "players-online", tickers, persist}'
curl -s http://127.0.0.1:6060/debug/vars | jq '.memstats | {HeapAlloc, NumGC, PauseTotalNs}'
```

Give each process its own port: for example, `6061` for the loginserver and `6060` for the
gameserver.

`persist` reports the database write queues (lanes), which have no size limit and so grow
while the database is slow or down:

| Field | Meaning |
| --- | --- |
| `queued` | jobs accepted and not finished, the running ones included |
| `held` | writes off the queue and not landed: waiting for the minute retry, or being written now |
| `oldestWait` | nanoseconds since the oldest unfinished job or unlanded write was accepted; `0` when there is none |
| `failed` | attempts at retried writes that returned an error or panicked, since the server started |
| `lost` | retried writes the shutdown ended without: the last attempt failed, the worker stopped waiting for them, or it had already closed and the write was dropped. Not every write dropped that way is counted (see below) |

A healthy server reads near zero. Alert on an `oldestWait` that keeps climbing, a `held`
that stays above zero, or a `failed` that keeps rising; the failed writes themselves are in
the log. `lost` moves only while the server shuts down, so the log is the lasting record of
which writes were lost.

`failed` and `lost` count only retried writes: the ones the persistence worker runs again
until they land, and whose outcome it therefore sees. Other database jobs log their own
errors and are not counted, the save of a character's row as it leaves the game among
them. A clan or fishing championship write refused because the worker had already closed is not
counted either: it is only in the log, as `write dropped` (clan) or `save dropped` (fishing
championship). Zero in both does not mean that every save landed.

## Failure Modes

A boot failure is printed to stderr by the `fx` lifecycle, and the process exits with status 1.
At that point the log files may not exist yet.

| Condition | Result | Covered by |
|-----------|--------|------------|
| `-logging` file missing or unreadable | boot fails: `open config <path>: ...` | `config.LoadFile` |
| unknown level name in any `*.level` key | boot fails: `unsupported log level "<value>"` | `TestBadLevelFails` |
| non-numeric `*.limit` / `*.count` | boot fails: `parse <key> as int64/int: ...` | `config.Properties` parsers |
| log directory cannot be created or a log file cannot be opened | boot fails with the OS error | `logging.Setup` |
| unsupported `logging.properties` key | boot continues; one `warn` event names the keys | `TestSetupWarnsUnsupportedKeysOnce` |
| missing optional `logging.properties` key (e.g. `.append`) | boot continues with the default; a `config property missing` warning goes to stderr only, because the file sinks are not open yet | `config.Properties` |
| a log file write fails at runtime (disk full) | the event is lost for that sink only. The other sinks still get it, `zerolog: could not write event: ...` goes to stderr, and the server keeps running. The next event is written normally. | zerolog multi-writer |
| a rotation rename fails at runtime (rename denied, file locked) | as in the JUL file handler, the failed shift is skipped and generation 0 is reopened empty, so its old contents are lost and logging continues | `TestRotatingFileKeepsWritingAfterRenameFailure` |
| generation 0 cannot be reopened after a rotation | that sink stops writing until restart; each later event prints `zerolog: could not write event: ...` to stderr, and the other sinks keep working | `rotatingFile.rotate` |
| `-debug-addr` cannot be bound (port in use, bad address) | boot fails: `listen for debug http on <addr>: ...` | `TestListenBusyAddrFails` |
| `-debug-addr` not loopback only, without [`-debug-allow-non-loopback`](ops/debug-listener.md) | boot fails: `listen for debug http on <addr>: host ... is not loopback only` | `TestListenRefusesNonLoopback` |
| `-debug-addr` omitted | no listener, and nothing is exposed | `TestListenEmptyAddrIsNoop` |
