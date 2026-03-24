from django.db import models


class Payment(models.Model):
    payment_id = models.CharField(max_length=64, unique=True)  # Snowflake ID from Go
    amount     = models.DecimalField(max_digits=10, decimal_places=2)
    currency   = models.CharField(max_length=3, default="USD")
    status     = models.CharField(max_length=20, default="pending")
    created_at = models.DateTimeField(auto_now_add=True)

    def __str__(self):
        return f"Payment {self.payment_id} — {self.amount} {self.currency}"
