from typing import Literal

from pydantic import BaseModel, Field


class OrchestratorRequest(BaseModel):
    message: str = Field(min_length=1)
    selected_file: str | None = None


class OrchestratorDecision(BaseModel):
    request_type: Literal["chat", "explain_file", "create_file", "edit_file", "error"]
    requires_files: bool
    target_files: list[str] = Field(default_factory=list)
    needs_confirmation: bool
    reason: str | None = Field(default=None, max_length=500)
