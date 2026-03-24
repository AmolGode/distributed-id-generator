from django.urls import path
from .views import CreatePaymentView

urlpatterns = [
    path("payment/", CreatePaymentView.as_view()),
]
