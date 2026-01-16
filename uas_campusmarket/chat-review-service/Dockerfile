FROM python:3.11-slim

WORKDIR /app

COPY requirements.txt .

# PERBAIKAN: Ditambahkan --default-timeout=1000
# Ini membuat pip menunggu lebih lama (1000 detik) jika koneksi lambat
RUN pip install --default-timeout=1000 --no-cache-dir -r requirements.txt

COPY . .

# Jalankan FastAPI dengan uvicorn
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8084"]