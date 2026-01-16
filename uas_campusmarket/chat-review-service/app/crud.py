from app.firebase import chat_ref, review_ref
from app.models import ChatMessage, Review
from datetime import datetime

def send_chat(chat: ChatMessage):
    new_chat = chat_ref.push({
        'sender_id': chat.sender_id,
        'receiver_id': chat.receiver_id,
        'product_id': chat.product_id,
        'message': chat.message,
        'timestamp': chat.timestamp
    })
    return new_chat.key

def get_chats(product_id: str, user1: str, user2: str):
    all_chats = chat_ref.order_by_child('product_id').equal_to(product_id).get()
    # Filter chat hanya antara 2 user
    chats = []
    for key, val in all_chats.items():
        if (val['sender_id'] in [user1,user2]) and (val['receiver_id'] in [user1,user2]):
            chats.append(val)
    return chats

def add_review(review: Review):
    new_review = review_ref.push({
        'buyer_id': review.buyer_id,
        'product_id': review.product_id,
        'rating': review.rating,
        'comment': review.comment,
        'timestamp': review.timestamp
    })
    return new_review.key

def get_reviews(product_id: str):
    all_reviews = review_ref.order_by_child('product_id').equal_to(product_id).get()
    return list(all_reviews.values()) if all_reviews else []

def get_conversations(user_id: str):
    # 1. Ambil pesan yang dikirim OLEH user
    sent_data = chat_ref.order_by_child('sender_id').equal_to(user_id).get()
    
    # 2. Ambil pesan yang diterima OLEH user
    received_data = chat_ref.order_by_child('receiver_id').equal_to(user_id).get()

    all_messages = []
    
    # PERBAIKAN: Cek dulu apakah datanya ada (tidak None) sebelum panggil .values()
    if sent_data:
        all_messages.extend(sent_data.values())
        
    if received_data:
        all_messages.extend(received_data.values())

    # Jika tidak ada chat sama sekali, langsung return kosong
    if not all_messages:
        return []

    # 3. Kelompokkan (Logika Anda sudah benar di sini)
    unique_chats = {}
    
    for msg in all_messages:
        # Konversi ke string untuk jaga-jaga tipe data beda
        u_id = str(user_id)
        s_id = str(msg.get('sender_id', ''))
        
        is_sender = (s_id == u_id)
        other_id = msg['receiver_id'] if is_sender else msg['sender_id']
        
        # Key unik: Produk + Lawan Bicara
        key = f"{msg['product_id']}_{other_id}"
        
        if key not in unique_chats:
            msg['other_user_id'] = other_id
            unique_chats[key] = msg
        else:
            # Ambil timestamp terbaru
            curr_ts = msg.get('timestamp', '')
            saved_ts = unique_chats[key].get('timestamp', '')
            if curr_ts > saved_ts:
                msg['other_user_id'] = other_id
                unique_chats[key] = msg

    # Urutkan chat berdasarkan waktu terbaru di paling atas (Opsional tapi bagus)
    result_list = list(unique_chats.values())
    result_list.sort(key=lambda x: x.get('timestamp', ''), reverse=True)
    
    return result_list