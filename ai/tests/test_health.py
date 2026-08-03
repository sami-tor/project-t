"""Tests for projectt_ai.health."""

from __future__ import annotations

from projectt_ai.health import HealthResponse, HealthStatus, status


def test_status_returns_serving() -> None:
    resp = status()
    assert resp.status is HealthStatus.SERVING


def test_status_has_message() -> None:
    resp = status()
    assert resp.message != ""


def test_status_serializes() -> None:
    resp = status()
    d = resp.model_dump()
    assert d["status"] == "SERVING"
    assert "message" in d


def test_status_serializes_to_json() -> None:
    resp = status()
    j = resp.model_dump_json()
    assert '"status":"SERVING"' in j


def test_health_response_validates_status() -> None:
    resp = HealthResponse(status=HealthStatus.DEGRADED, message="degraded")
    assert resp.status is HealthStatus.DEGRADED
    assert resp.message == "degraded"


def test_health_response_default_message() -> None:
    resp = HealthResponse(status=HealthStatus.SERVING)
    assert resp.message == ""


def test_health_status_is_str_enum() -> None:
    assert HealthStatus.SERVING == "SERVING"
    assert isinstance(HealthStatus.SERVING, HealthStatus)
