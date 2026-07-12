from pydantic import BaseModel, Field


class ChatResult(BaseModel):
    answer: str = Field(min_length=1)
