"""Every call to the bridge goes to WHATSAPP_API_BASE_URL and carries the configured bearer token."""

import pytest

import whatsapp

TOKEN_VARS = ("WHATSAPP_API_BASE_URL", "WHATSAPP_API_TOKEN", "WEBHOOK_ADMIN_TOKEN",
              "WHATSAPP_REMOTE_TOKEN", "WHATSAPP_MCP_TRANSPORT")


class FakeResponse:
    status_code = 200
    text = "{}"
    headers = {}

    def json(self):
        return {"success": True, "message": "ok", "filename": "f", "path": "/tmp/f"}


@pytest.fixture
def calls(monkeypatch):
    for name in TOKEN_VARS:
        monkeypatch.delenv(name, raising=False)
    seen = []

    def fake_post(url, json=None, headers=None, **kwargs):
        seen.append((url, headers or {}))
        return FakeResponse()

    def fake_request(method, url, headers=None, **kwargs):
        seen.append((url, headers or {}))
        return FakeResponse()

    monkeypatch.setattr(whatsapp.requests, "post", fake_post)
    monkeypatch.setattr(whatsapp.requests, "request", fake_request)
    return seen


def call_every_endpoint():
    whatsapp.send_message("5215500000001", "hola")
    whatsapp.download_media("ABC123", "5215500000001@s.whatsapp.net")
    whatsapp.request_chat_history("5215500000001@s.whatsapp.net", 10)
    whatsapp.list_listeners()


def test_default_base_url_and_no_token(calls):
    call_every_endpoint()
    assert [url for url, _ in calls] == [
        "http://127.0.0.1:8080/api/send",
        "http://127.0.0.1:8080/api/download",
        "http://127.0.0.1:8080/api/history/backfill",
        "http://127.0.0.1:8080/api/listeners",
    ]
    assert all("Authorization" not in headers for _, headers in calls)


def test_custom_base_url(calls, monkeypatch):
    monkeypatch.setenv("WHATSAPP_API_BASE_URL", "http://127.0.0.1:9090/api/")
    whatsapp.send_message("5215500000001", "hola")
    assert calls[0][0] == "http://127.0.0.1:9090/api/send"


def test_api_token_on_every_call(calls, monkeypatch):
    monkeypatch.setenv("WHATSAPP_API_TOKEN", "full-access-token-for-tests")
    call_every_endpoint()
    assert len(calls) == 4
    assert all(h.get("Authorization") == "Bearer full-access-token-for-tests" for _, h in calls)


def test_legacy_token_name(calls, monkeypatch):
    monkeypatch.setenv("WEBHOOK_ADMIN_TOKEN", "legacy-token-for-tests")
    whatsapp.download_media("ABC123", "5215500000001@s.whatsapp.net")
    assert calls[0][1].get("Authorization") == "Bearer legacy-token-for-tests"


def test_http_mode_always_uses_the_remote_token(calls, monkeypatch):
    monkeypatch.setenv("WHATSAPP_MCP_TRANSPORT", "http")
    monkeypatch.setenv("WHATSAPP_API_TOKEN", "full-access-token-for-tests")
    monkeypatch.setenv("WHATSAPP_REMOTE_TOKEN", "remote-token-for-tests-0123456789abcdef")
    call_every_endpoint()
    assert all(h.get("Authorization") == "Bearer remote-token-for-tests-0123456789abcdef" for _, h in calls)
