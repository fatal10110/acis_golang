# Debug Listener Address

`-debug-addr host:port` on the gameserver and the loginserver serves `pprof`, `expvar` and the
operator APIs ([Debug Endpoints](../run-servers.md#debug-endpoints)). `pprof` and `expvar` have no
authentication, so both servers refuse to start when the address reaches beyond loopback:

```
listen for debug http on :6060: host "" is not loopback only; pass -debug-allow-non-loopback to bind it anyway
```

| `-debug-addr` | Without `-debug-allow-non-loopback` |
|---|---|
| omitted or empty | no listener |
| `127.0.0.1:6060`, `[::1]:6060`, `localhost:6060` | starts |
| `:6060` (an empty host binds every interface), `0.0.0.0:6060`, `[::]:6060` | boot fails |
| any other IP address | boot fails |
| a host name | starts only when every address it resolves to is loopback |

A host name is resolved once at boot, and the listener binds one of the addresses that was checked,
IPv4 first. A name that does not resolve fails boot.

## Binding Wider

`-debug-allow-non-loopback` turns the check off:

```bash
gameserver -debug-addr 10.0.0.5:6060 -debug-allow-non-loopback ...
```

Anyone who reaches that port can then read heap dumps, goroutine stacks and the command line, so
restrict it with a firewall. The flag does not open the operator APIs: the IP ban API and the item
API still answer `403` to every peer that is not loopback.
