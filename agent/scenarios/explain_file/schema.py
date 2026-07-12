from pydantic import BaseModel, Field


class ExplainFileResult(BaseModel):
    answer: str = Field(min_length=1)
