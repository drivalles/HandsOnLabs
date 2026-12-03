SCRIPT_DIR=$(dirname "$(realpath "$0")")
PARENT_DIR=$(dirname "$SCRIPT_DIR")

cd "$PARENT_DIR" || exit
mkdir -p certs
openssl genrsa -out certs/ca.key 4096
openssl req -x509 -new -nodes -key certs/ca.key -sha256 -days 3650 -out certs/ca.crt -subj "/CN=My Local CA"

openssl req -new -nodes -newkey rsa:2048 -keyout certs/certificate.key -out certs/certificate.csr \
  -subj "/C=US/ST=State/L=City/O=Organization/OU=Department/CN=leaddial.test" \
  -addext "subjectAltName=DNS:localhost,DNS:app.leaddial.test,IP:127.0.0.1"

openssl x509 -req -in certs/certificate.csr -CA certs/ca.crt -CAkey certs/ca.key -CAcreateserial -out certs/certificate.crt -days 365 -sha256