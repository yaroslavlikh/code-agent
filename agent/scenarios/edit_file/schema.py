from pydantic import BaseModel, Field


class EditFileResult(BaseModel):
    path: str = Field(min_length=1)
    new_content: str
    explanation: str | None = None
