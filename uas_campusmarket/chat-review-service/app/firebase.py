import os
import firebase_admin
from firebase_admin import credentials, db

# Pastikan file serviceAccountKey.json ada di dalam folder 'app'
cred_path = os.path.join(os.path.dirname(__file__), "serviceAccountKey.json")

if not firebase_admin._apps:
    cred = credentials.Certificate(cred_path)
    firebase_admin.initialize_app(cred, {
        # INI URL DATABASE KAMU YANG SUDAH SAYA PERBAIKI:
'databaseURL': 'https://uascampusmarket-250f6-default-rtdb.asia-southeast1.firebasedatabase.app/'   })

# Root references
chat_ref = db.reference('chats')
review_ref = db.reference('reviews')