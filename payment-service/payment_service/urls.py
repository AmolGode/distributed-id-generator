from django.contrib import admin
from django.urls import path, include
from django.http import HttpResponse
from prometheus_client import generate_latest


def metrics_view(request):
    return HttpResponse(generate_latest(), content_type="text/plain; version=0.0.4")


urlpatterns = [
    path('admin/', admin.site.urls),
    path("api/", include("payments.urls")),
    path("metrics", metrics_view),
]
