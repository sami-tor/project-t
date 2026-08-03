"""Health status for the Project-T AI layer.

Used by the AI gateway (Phase 10) to report liveness/readiness to the Go data
plane. Phase 1 provides a deterministic status function; downstream-gated
readiness arrives with the orchestrator.
"""

from __future__ import annotations

from enum import Enum

from pydantic import BaseModel


class HealthStatus(str, Enum):
    """AI layer health status, mirroring the proto HealthStatus enum."""

    SERVING = "SERVING"
    NOT_SERVING = "NOT_SERVING"
    DEGRADED = "DEGRADED"


class HealthResponse(BaseModel):
    """A health check response."""

    status: HealthStatus
    message: str = ""


def status() -> HealthResponse:
    """Return the current AI layer health.

    Phase 1: always SERVING (the workspace is up). Phase 10+ gates on model
    gateway availability, vector store connectivity, and orchestrator health.
    """
    return HealthResponse(status=HealthStatus.SERVING, message="ai layer ready")
