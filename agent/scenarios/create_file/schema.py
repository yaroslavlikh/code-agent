from pydantic import BaseModel, Field


class CreateFileResult(BaseModel):
    path: str = Field(min_length=1)
    content: str
    explanation: str | None = None
