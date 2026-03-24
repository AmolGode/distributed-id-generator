FROM python:3.12-slim
WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY . .

# Generate Python protobuf stubs inside container
RUN python -m grpc_tools.protoc \
      -I proto \
      --python_out=proto \
      --grpc_python_out=proto \
      proto/id.proto

RUN python manage.py migrate --run-syncdb

EXPOSE 8000
CMD ["gunicorn", "payment_service.wsgi:application", \
     "--bind", "0.0.0.0:8000", \
     "--workers", "4", \
     "--threads", "2"]
