import time

from rest_framework.views import APIView
from rest_framework.response import Response
from rest_framework import status

from .models import Payment
from .grpc_client import generate_id
from .metrics import payment_requests_total, payment_latency


class CreatePaymentView(APIView):
    def post(self, request):
        start = time.time()
        try:
            amount   = request.data.get("amount")
            currency = request.data.get("currency", "USD")

            if not amount:
                payment_requests_total.labels(status="error").inc()
                return Response({"error": "amount is required"}, status=400)

            payment_id = generate_id("payment")

            payment = Payment.objects.create(
                payment_id=payment_id,
                amount=amount,
                currency=currency,
                status="pending",
            )

            payment_requests_total.labels(status="success").inc()
            return Response({
                "payment_id": payment.payment_id,
                "amount": str(payment.amount),
                "currency": payment.currency,
                "status": payment.status,
            }, status=status.HTTP_201_CREATED)

        except Exception as e:
            payment_requests_total.labels(status="error").inc()
            return Response({"error": str(e)}, status=500)

        finally:
            payment_latency.observe(time.time() - start)
