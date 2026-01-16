from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware  # 1. IMPORT WAJIB
from app.models import ChatMessage, Review
from app import crud
from datetime import datetime

app = FastAPI(title="Chat & Review Service")


@app.get("/my-chats/{user_id}")
def get_my_chat_list_endpoint(user_id: str):
    chats = crud.get_conversations(user_id)
    return {"chats": chats}
# ==========================================
# 2. KONFIGURASI CORS (TAMBAHKAN INI)
# ==========================================
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],  # Izinkan semua asal (termasuk localhost browser)
    allow_credentials=True,
    allow_methods=["*"],  # Izinkan semua method (GET, POST, OPTIONS, dll)
    allow_headers=["*"],  # Izinkan semua header
)
# ==========================================

# ===================
# CHAT ROUTES
# ===================
@app.post("/chat")
def send_chat_message(chat: ChatMessage):
    if not chat.timestamp:
        chat.timestamp = datetime.utcnow().isoformat()
    key = crud.send_chat(chat)
    return {"message": "Chat sent", "chat_id": key}

@app.get("/chat/{product_id}/{user1}/{user2}")
def get_chat_messages(product_id: str, user1: str, user2: str):
    chats = crud.get_chats(product_id, user1, user2)
    return {"chats": chats}

# ===================
# REVIEW ROUTES
# ===================
@app.post("/review")
def create_review(review: Review):
    if not review.timestamp:
        review.timestamp = datetime.utcnow().isoformat()
    key = crud.add_review(review)
    return {"message": "Review added", "review_id": key}

@app.get("/reviews/{product_id}")
def get_reviews_for_product(product_id: str):
    reviews = crud.get_reviews(product_id)
    return {"reviews": reviews}


# ===================
# RUN UVICORN
# ===================
if __name__ == "__main__":
    import uvicorn
    # Host 0.0.0.0 penting agar bisa diakses dari luar container
    uvicorn.run(app, host="0.0.0.0", port=8084)