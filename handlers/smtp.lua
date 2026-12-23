-- Minimal fake SMTP server
--
-- Run:
--   gonetsim handlers/smtp.lua@:2525
--   gonetsim handlers/smtp.lua@:465 --tls   -- implicit TLS, no STARTTLS
--
-- Test:
--   nc -C 127.0.0.1 2525
--   nc -C 127.0.0.1 465

local DELAY_MS = 0
local DOMAIN = "gonetsim.local"

local B64_USERNAME_PROMPT = "VXNlcm5hbWU6" -- base64("Username:")
local B64_PASSWORD_PROMPT = "UGFzc3dvcmQ6" -- base64("Password:")

----------------------------------------
--
-- Utils
--
----------------------------------------

-- envelope_addr strips the angle brackets from an SMTP path argument,
-- e.g. "<user@host>" becomes "user@host"; a bare address is returned unchanged.
local function envelope_addr(arg)
	return arg:match("<([^>]*)>") or arg
end

local NUL = string.char(0)

-- split_nul splits "a\0b\0c" into a table of fields and returns the resulting
-- table as an array
local function split_nul(s)
	local parts, start = {}, 1
	local i = s:find(NUL, 1, true)
	while i do
		parts[#parts + 1] = s:sub(start, i - 1)
		start = i + 1
		i = s:find(NUL, start, true)
	end
	parts[#parts + 1] = s:sub(start)
	return parts
end

----------------------------------------
--
-- SMTP Functions
--
----------------------------------------

-- do_auth receives a connection and the AUTH argument, then performs auth with
-- one of the supported mechanisms (PLAIN, LOGIN)
local function do_auth(conn, arg)
	local mech = arg:match("^(%S+)")
	local payload

	if mech == "PLAIN" then
		local b64 = arg:match("^PLAIN%s+(%S+)")
		if not b64 then
			conn:write("334 \r\n")
			b64 = conn:read_line()
			if not b64 then return end
			b64 = b64:gsub("%s+$", "")
		end
		payload = crypto.base64:decode(b64)
	elseif mech == "LOGIN" then
		conn:write("334 " .. B64_USERNAME_PROMPT .. "\r\n")
		local user = conn:read_line()
		if not user then return end
		conn:write("334 " .. B64_PASSWORD_PROMPT .. "\r\n")
		local pass = conn:read_line()
		if not pass then return end
		user = crypto.base64:decode(user)
		pass = crypto.base64:decode(pass)
		if not user or not pass then
			conn:write("501 5.5.2 Error: malformed base64 in AUTH\r\n")
			return
		end
		payload = user .. NUL .. pass
	else
		conn:write("504 5.5.4 Unsupported authentication mechanism\r\n")
		return
	end

	if not payload then
		log:warn("malformed base64 in AUTH " .. mech)
		conn:write("501 5.5.2 Error: malformed base64 in AUTH\r\n")
		return
	end

	local parts = split_nul(payload)
	local user, pass = parts[1] or "?", parts[2] or "?"
	if mech == "PLAIN" then
		-- PLAIN payload is authzid NUL authcid NUL passwd
		user, pass = parts[2] or "?", parts[3] or "?"
	end
	capture:comment("auth: " .. user .. " / " .. pass)
	log:info("AUTH " .. mech .. " captured")
	conn:write("235 2.7.0 Authentication successful\r\n")
end

-- handle is the entrypoint for each connection and coordinates the logic
function handle(conn)
	local sender, recipients = nil, {}

	conn:write("220 " .. DOMAIN .. " ESMTP GoNetSim\r\n")

	while true do
		local line = conn:read_line()
		if not line then break end
		line = line:gsub("%s+$", "")

		if line ~= "" then
			capture:comment("smtp: " .. line)
		end

		local cmd = line:match("^(%a+)") or ""
		local arg = line:match("^%a+%s+(.+)$") or ""

		if cmd == "EHLO" then
			conn:write("250-" .. DOMAIN .. " greets " .. (arg ~= "" and arg or "client") .. "\r\n")
			conn:write("250-PIPELINING\r\n")
			conn:write("250-8BITMIME\r\n")
			conn:write("250-SIZE 10485760\r\n")
			conn:write("250 OK\r\n")
		elseif cmd == "HELO" then
			conn:write("250 " .. DOMAIN .. "\r\n")
		elseif cmd == "MAIL" then
			sender = envelope_addr(arg)
			recipients = {}
			if handler:has("sender:" .. sender) then
				log:info("repeat sender: " .. sender)
			end
			handler:set("sender:" .. sender, "1")
			conn:sleep(DELAY_MS)
			conn:write("250 2.1.0 OK\r\n")
		elseif cmd == "RCPT" then
			recipients[#recipients + 1] = envelope_addr(arg)
			conn:write("250 2.1.5 OK\r\n")
		elseif cmd == "DATA" then
			if not sender then
				conn:write("503 5.5.1 Error: need MAIL command\r\n")
			else
				conn:write("354 End data with <CR><LF>.<CR><LF>\r\n")
				local msg = conn:read_until("\r\n.\r\n")
				if not msg then break end
				msg = msg:gsub("\r\n%.\r\n$", "\r\n")
				msg = msg:gsub("\r\n%.%.", "\r\n.")
				capture:comment("message: " .. msg)
				local mails = tonumber(handler:get("mails")) or 0
				mails = mails + 1
				handler:set("mails", tostring(mails))
				log:info(("mail #%d from %s to %d recipient(s), %d bytes"):format(mails, sender, #recipients, #msg))
				conn:write("250 2.0.0 OK: queued\r\n")
			end
		elseif cmd == "AUTH" then
			do_auth(conn, arg)
		elseif cmd == "RSET" then
			sender, recipients = nil, {}
			conn:write("250 2.0.0 OK\r\n")
		elseif cmd == "NOOP" then
			conn:write("250 2.0.0 OK\r\n")
		elseif cmd == "VRFY" then
			conn:write("252 2.1.5 Cannot VRFY user\r\n")
		elseif cmd == "HELP" then
			conn:write("214-Commands: EHLO HELO MAIL RCPT DATA AUTH RSET NOOP VRFY HELP QUIT\r\n")
			conn:write("214 End of HELP info\r\n")
		elseif cmd == "QUIT" then
			conn:write("221 2.0.0 Bye\r\n")
			break
		else
			conn:write("500 5.5.2 Error: command not recognized\r\n")
		end
	end
end