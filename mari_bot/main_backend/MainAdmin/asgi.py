import os
from django.core.asgi import get_asgi_application
from channels.routing import ProtocolTypeRouter, URLRouter
from channels.auth import AuthMiddlewareStack
from django.urls import path
from Services.Chatbot import consumer

os.environ.setdefault('DJANGO_SETTINGS_MODULE', 'MainAdmin.settings')

application = ProtocolTypeRouter({
  "http" : get_asgi_application(),

  "websocket" : AuthMiddlewareStack(
    URLRouter(
      [
        path("ws/chatbot/<str:user_id>/",consumer.MariConsumer.as_asgi()),
      ]
    )
  )
})