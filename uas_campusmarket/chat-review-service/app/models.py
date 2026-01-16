from pydantic import BaseModel
from typing import List

class ChatMessage(BaseModel):
    sender_id: str
    receiver_id: str
    product_id: str
    message: str
    timestamp: str

class Review(BaseModel):
    buyer_id: str
    product_id: str
    rating: int
    comment: str
    timestamp: str
