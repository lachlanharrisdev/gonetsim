# Lua handler API

A handler is a plain Lua 5.1 file. It defines one or two entry points. GoNetSim
calls them as connections and datagrams arrive. Every connection and every
datagram runs in an isolated, sandboxed Lua state.

All sizes in this document are bytes. A binary string means a Lua string that
may contain any byte value, including NUL.

## Entry points

Define at least one of these two functions.

```lua
function handle(conn)                -- TCP: called once per connection
function handle_packet(data, peer)   -- UDP: called once per datagram
```

`handle` returns when the connection is finished. Returning ends it. It is not
called again for the same connection. `handle_packet` must return the reply as
a binary string, or nil to stay silent. Returning a non-string, non-nil value
is an error.

### The peer argument (UDP)

`peer` is a table describing the sender:

| Field | Meaning |
|---|---|
| `peer.addr` | the full address as a string, e.g. `127.0.0.1:53531` |
| `peer.ip` | the IP address as a string |
| `peer.port` | the source port as a number |

`peer.ip` and `peer.port` are nil for non-UDP addresses.

## The conn object (TCP)

`conn` wraps one TCP connection, with optional TLS above the capture recorder.
All reads and writes are binary-safe.

### conn:read(n)

```lua
conn:read(n)   -- returns a binary string of up to n bytes, or nil at end of stream
```

Returns whatever is available now, up to `n` bytes. It does not wait for
exactly `n` bytes. Returns nil on a clean end of stream. Raises an error when
`n` is not a positive integer, or exceeds 1048576.

### conn:read_line()

```lua
conn:read_line()   -- returns the line including its "\n", or nil at end of stream
```

Reads through the next newline (the newline is included in the result). At end
of stream, it returns any final unterminated text as a partial line, or nil when
nothing remains. A line longer than 1048576 bytes raises an error.

### conn:read_until(delim)

```lua
conn:read_until(delim)   -- returns a binary string ending with delim
```

Reads until `delim` (a string) appears. The result includes `delim`. At end of
stream, it returns any final text without `delim`, or nil when nothing remains.
Raises an error when `delim` is empty or the accumulated read exceeds
1048576 bytes.

### conn:write(s)

```lua
conn:write(s)   -- writes the binary string s
```

### conn:sleep(ms)

```lua
conn:sleep(ms)   -- pauses the handler for ms milliseconds
```

Capped at one hour. Sleep counts as script activity, so it continues the 
connection's idle timeout instead of letting the connection idle out.

### conn:close()

```lua
conn:close()   -- closes the connection
```

### Addresses

```lua
conn:remote()      -- "ip:port" string of the peer
conn:local()       -- "ip:port" string of the listening side
conn:remote_ip()   -- peer IP as a string, or nil
conn:remote_port() -- peer port as a number, or nil
conn:local_port()  -- local port as a number, or nil
```

The port accessors return nil for non-TCP addresses.

### conn:sni(), conn:tls()

```lua
conn:sni()   -- the TLS server name the client asked for, or nil
conn:tls()   -- a table { version = "...", cipher = "..." }, or nil
```

Both perform the TLS handshake on first use. They return nil on a plain
(non-TLS) connection or when the handshake fails. Handshake failures are
logged at info level.

### Per-connection store

The conn object carries the connection-scoped store methods directly:

```lua
conn:get(key)            -- value string, or nil
conn:set(key, value)     -- true, or false plus an error message string
conn:has(key)            -- boolean
conn:delete(key)         -- removes the key
```

## State stores

| Store | Visible to |
|---|---|
| `conn` (methods on the conn object) | one TCP connection |
| `handler` | every connection of one handler, for the whole run |
| `global` | every listener in the process |

```lua
handler:get(key)         -- value string, or nil
handler:set(key, value)  -- true, or false plus an error message string
handler:has(key)         -- boolean
handler:delete(key)      -- removes the key
```

`set` accepts any string up to the limits above and returns `false, "<reason>"`
when a limit is reached. The reason is one of "key must not be empty", "key
exceeds maximum size of 4096 bytes", "value exceeds maximum size of 1048576
bytes", or "state limit of 68719476736 bytes exceeded". Deleting keys frees
budget. The budget is shared, such that a handler that fills it can starve other
listeners.

Values persist for the whole run, but nothing is written to disk, so state is 
lost when the process exits.

## Logging

Every Lua API module is called with a colon, including stateless ones — the
colon passes the receiver, and every API function expects it there. Write
`random:int(1, 10)`, `crypto.base64:encode(s)`, `log:info(...)`; a period call
like `random.int(1, 10)` is an error. The lone exception is `print`, a plain
function called without a receiver.

```lua
log:debug(...)   -- visible only with --log-level debug
log:info(...)
log:warn(...)
log:error(...)
```

All arguments are converted to strings and joined with a single space. Messages
are prefixed with the listener's name in the terminal and go to stderr.

```lua
print(...)   -- an alias for log:info(...)
```

## Capture comments

```lua
capture:comment("client sent a base64 blob")
```

Attaches text to the packet most recently read or written by this handler. The
comment appears on that packet in Wireshark. If no packet has been written yet,
or the last packet already carries a comment, the text attaches to the next
packet instead. Text longer than 256 bytes is truncated. With capture disabled
(`--no-pcap`) the call does nothing.

## Randomness

Randomness uses the host's cryptographic random source.

```lua
random:int(min, max)   -- uniform integer in [min, max] inclusive
random:bytes(n)        -- n random bytes as a binary string
random:uuid()          -- an RFC 4122 version 4 UUID string
```

`random:int` raises an error when min exceeds max. Usable range is plus or minus 
2^53. `random:bytes` raises an error for negative counts and for counts above 
1048576.

## Crypto

Encoding helpers for binary-safe data exchange. Functions that transform
untrusted input return `nil` plus a reason on bad input data instead of
raising, so handlers can respond in-protocol (see Failures below). Wrong
argument types still raise.

### crypto.base64

```lua
crypto.base64:encode(s)   -- standard base64 of the binary string s
crypto.base64:decode(s)   -- decoded binary string, or nil with a reason
```

`encode` accepts any binary string and always emits the standard alphabet.
`decode` is lenient: it accepts the standard and URL-safe alphabets, with or
without padding — real-world implementations send all four variants. When
every attempt fails it returns nil and the reason, e.g.
`illegal base64 data at input byte 4`.

```lua
local s, err = crypto.base64:decode(data)
if not s then
    log:warn("bad base64:", err)
    conn:write("501 syntax error\r\n")
    return
end
```

### crypto.hex

```lua
crypto.hex:encode(s)   -- standard hex of the binary string s
crypto.hex:decode(s)   -- decoded binary string, or nil with a reason
```

`encode` accepts any binary string. `decode` accepts case-insensitive hex input
(0-9, A-F).

```lua
local s, err = crypto.base64:decode(data)
if not s then
    log:warn("bad hex:", err)
    return
end
```

## Failures

API errors come in two kinds, and a handler treats them differently:

- **Script bugs raise a hard error.** Wrong argument types, out-of-range
  values, oversized requests. A hard error ends the handler and its
  connection, and GoNetSim logs the failure with a Lua stack trace. Fix the
  script.
- **Bad input data is a soft failure: the function returns `nil` plus a
  reason.** Invalid base64, malformed escapes — anything that depends on what
  the client sent. The connection stays alive; the handler decides what the
  protocol does about it: log, annotate the capture, send a protocol error
  reply, close the connection, or ignore it.

## Sandbox Availability

Available libraries: `base` (pruned, see below), `string`, `table`, `math`.

Never opened, therefore absent: `io`, `os`, `package`, `coroutine`, `debug`.

Explicitly removed from base: `dofile`, `loadfile`, `load`, `loadstring`,
`require`, `collectgarbage`, `newproxy`, `rawget`, `rawset`, `rawequal`,
`rawlen`, `getfenv`, `setfenv`, `module`.

## Example UDP handler

```lua
function handle_packet(data, peer)
    log:info("packet from", peer.ip, peer.port)
    if data:find("who") then
        return "gonetsim"
    end
    return nil
end
```

## Example TCP handler

```lua
function handle(conn)
    conn:write("220 example ready\r\n")
    while true do
        local line = conn:read_line()
        if not line then
            break   -- clean end of stream
        end
        log:info("client said", line)
        conn:write("250 ok\r\n")
    end
end
```

## Limits

| What | Limit |
|---|---|
| `conn:read`, `conn:read_line`, `conn:read_until` | 1048576 bytes per call (1 MiB) |
| `conn:sleep` | 3600000 ms (1 hour) |
| Store keys | 4096 bytes |
| Store values | 1048576 bytes (1 MiB) |
| Store budget | 68719476736 bytes (64 MiB), shared by all stores in the process |
| `capture:comment` | 256 bytes, longer text is truncated |
| `random:bytes` | 1048576 bytes per call (1 MiB) |