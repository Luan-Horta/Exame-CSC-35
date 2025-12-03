# Subir Ponte e Servidor
docker compose up --build servidor ponte

# Testar via curl no Windows
curl.exe -v -x http://127.0.0.1:8080 http://www.example.com

# (Opcional) Parar containers
docker compose down