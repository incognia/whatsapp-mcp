"""Serving the MCP server to a remote client (such as Muse on the user's tailnet) over Streamable HTTP.

Stdio stays the default. With WHATSAPP_MCP_TRANSPORT=http the server listens on one explicit IP
address (never a wildcard), requires WHATSAPP_REMOTE_TOKEN as a bearer token on every request, and
refuses requests a web page could forge (an Origin header, a foreign Host). Its calls to the bridge
carry the same remote token (whatsapp.bridge_headers), so the bridge applies its remote profile.
"""

import hmac
import ipaddress
import os
import re
from dataclasses import dataclass
from typing import Mapping, Optional, Tuple

DEFAULT_MCP_PORT = 8765
MIN_REMOTE_TOKEN_LENGTH = 32  # the bridge refuses shorter remote tokens too
_HOST_LABEL = r"[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?"
_HOST_NAME = re.compile(rf"{_HOST_LABEL}(?:\.{_HOST_LABEL})*")


class ConfigError(ValueError):
    """A transport setting that must stop the server at start-up."""


@dataclass(frozen=True)
class TransportConfig:
    transport: str  # "stdio" or "http"
    bind: Optional[str] = None
    port: int = DEFAULT_MCP_PORT
    token: Optional[str] = None
    allowed_hosts: Tuple[str, ...] = ()  # exact host names accepted besides the bind address


def http_mode(env: Mapping[str, str] = os.environ) -> bool:
    """Whether the server is configured to be served over HTTP (tools are chosen accordingly)."""
    return env.get("WHATSAPP_MCP_TRANSPORT", "").strip().lower() == "http"


def load_transport_config(env: Mapping[str, str] = os.environ) -> TransportConfig:
    """Read and validate the transport settings; raise ConfigError on anything unsafe or unknown."""
    transport = env.get("WHATSAPP_MCP_TRANSPORT", "").strip().lower() or "stdio"
    if transport == "stdio":
        return TransportConfig("stdio")
    if transport != "http":
        raise ConfigError(f"WHATSAPP_MCP_TRANSPORT must be stdio or http, not {transport!r}")

    raw_bind = env.get("WHATSAPP_MCP_BIND", "").strip()
    if not raw_bind:
        raise ConfigError("WHATSAPP_MCP_BIND is required with WHATSAPP_MCP_TRANSPORT=http "
                          "(the Tailscale IP, from `tailscale ip -4`)")
    try:
        address = ipaddress.ip_address(raw_bind.strip("[]"))
    except ValueError:
        raise ConfigError(f"WHATSAPP_MCP_BIND must be a single IP address, not {raw_bind!r}") from None
    if address.is_unspecified:
        raise ConfigError(f"WHATSAPP_MCP_BIND={raw_bind} would listen on every network; "
                          "use one address, such as the Tailscale IP")

    raw_port = env.get("WHATSAPP_MCP_PORT", "").strip()
    try:
        port = int(raw_port) if raw_port else DEFAULT_MCP_PORT
    except ValueError:
        raise ConfigError("WHATSAPP_MCP_PORT must be a number") from None
    if not 1 <= port <= 65535:
        raise ConfigError("WHATSAPP_MCP_PORT must be between 1 and 65535")

    token = env.get("WHATSAPP_REMOTE_TOKEN", "").strip()
    if not token:
        raise ConfigError("WHATSAPP_REMOTE_TOKEN is required with WHATSAPP_MCP_TRANSPORT=http")
    if len(token) < MIN_REMOTE_TOKEN_LENGTH:
        raise ConfigError(f"WHATSAPP_REMOTE_TOKEN must be at least {MIN_REMOTE_TOKEN_LENGTH} characters")
    allowed_hosts = []
    for entry in env.get("WHATSAPP_MCP_ALLOWED_HOSTS", "").split(","):
        name = entry.strip().lower().rstrip(".")
        if not name:
            continue
        if not _HOST_NAME.fullmatch(name):
            raise ConfigError(f"WHATSAPP_MCP_ALLOWED_HOSTS: {entry.strip()!r} is not a host name "
                              "(list exact names, such as the Tailscale MagicDNS name; no wildcards)")
        allowed_hosts.append(name)
    return TransportConfig("http", bind=str(address), port=port, token=token, allowed_hosts=tuple(allowed_hosts))


def _host_without_port(host: str) -> str:
    """'100.64.0.10:8765' -> '100.64.0.10'; '[fd7a::1]:8765' -> 'fd7a::1'."""
    host = host.strip()
    if host.startswith("["):
        return host[1:host.find("]")] if "]" in host else host
    if host.count(":") == 1:
        return host.split(":", 1)[0]
    return host


def _host_allowed(host: str, bind: str, names: Tuple[str, ...] = ()) -> bool:
    """Whether a Host header names the bind address or one of the listed host names."""
    host = _host_without_port(host).lower().rstrip(".")
    if host in names:
        return True
    try:
        return ipaddress.ip_address(host) == ipaddress.ip_address(bind)
    except ValueError:
        return False


class RemoteAccessMiddleware:
    """ASGI middleware run before any MCP handling: Origin and Host checks (403), then the bearer token (401)."""

    def __init__(self, app, token: str, bind: str, allowed_hosts: Tuple[str, ...] = ()):
        self.app = app
        self.token = token.encode()
        self.bind = bind
        self.allowed_hosts = tuple(allowed_hosts)

    async def __call__(self, scope, receive, send):
        if scope["type"] != "http":
            return await self.app(scope, receive, send)
        headers = {k.decode("latin-1").lower(): v.decode("latin-1") for k, v in scope.get("headers", [])}
        if "origin" in headers:
            return await _reply(send, 403, "requests from web pages are not allowed")
        if not _host_allowed(headers.get("host", ""), self.bind, self.allowed_hosts):
            return await _reply(send, 403, "unexpected Host header")
        scheme, _, given = headers.get("authorization", "").partition(" ")
        if scheme.lower() != "bearer" or not hmac.compare_digest(given.strip().encode(), self.token):
            return await _reply(send, 401, "a valid bearer token is required",
                                [(b"www-authenticate", b'Bearer realm="whatsapp-mcp"')])
        return await self.app(scope, receive, send)


async def _reply(send, status: int, message: str, extra_headers=None):
    body = ('{"error": "%s"}' % message).encode()
    headers = [(b"content-type", b"application/json"), (b"content-length", str(len(body)).encode())]
    await send({"type": "http.response.start", "status": status, "headers": headers + (extra_headers or [])})
    await send({"type": "http.response.body", "body": body})


def build_http_app(mcp, config: TransportConfig):
    """The Streamable HTTP app of `mcp`, behind RemoteAccessMiddleware, accepting only the bind address."""
    from mcp.server.transport_security import TransportSecuritySettings

    mcp.settings.host = config.bind
    mcp.settings.port = config.port
    host = f"[{config.bind}]" if ":" in config.bind else config.bind
    hosts = [host, *config.allowed_hosts]
    # The SDK's own rebinding check, aligned with ours: the bind address and the listed names only,
    # and no browser origin
    mcp.settings.transport_security = TransportSecuritySettings(
        enable_dns_rebinding_protection=True, allowed_hosts=[h for name in hosts for h in (name, f"{name}:*")],
        allowed_origins=[])
    return RemoteAccessMiddleware(mcp.streamable_http_app(), config.token, config.bind, config.allowed_hosts)


def serve_http(mcp, config: TransportConfig):  # pragma: no cover - exercised by the smoke test
    """Run the HTTP app with uvicorn on the bind address; access logs off (no URLs or headers logged)."""
    import uvicorn

    print(f"Serving MCP over HTTP on {config.bind}:{config.port} (remote token present)")
    uvicorn.run(build_http_app(mcp, config), host=config.bind, port=config.port, access_log=False,
                log_level="warning")
