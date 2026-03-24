import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(__file__), '..', 'proto'))
import id_pb2
import id_pb2_grpc
import grpc

# Module-level — created once when Django starts, reused for all requests
_channel = None
_stub = None


def get_stub():
    global _channel, _stub
    if _stub is None:
        host = os.getenv("ID_SERVICE_HOST", "localhost:50051")
        cert_path = os.path.join(os.path.dirname(__file__), '..', 'certs', 'server.crt')
        with open(cert_path, 'rb') as f:
            creds = grpc.ssl_channel_credentials(root_certificates=f.read())
        _channel = grpc.secure_channel(
            host,
            creds,
            options=[
                ('grpc.max_connection_idle_ms', 30000),
                ('grpc.keepalive_time_ms', 10000),
            ]
        )
        _stub = id_pb2_grpc.IDServiceStub(_channel)
    return _stub


def generate_id(service_name: str) -> str:
    stub = get_stub()
    request = id_pb2.GenerateIDRequest(service_name=service_name)
    response = stub.GenerateID(request, timeout=5)
    return response.id
