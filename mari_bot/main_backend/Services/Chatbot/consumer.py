from channels.generic.websocket import AsyncWebsocketConsumer
from Functions.Chatgpts import prod
from django.core.cache import cache
from channels.db import database_sync_to_async
import json

chatgpt = prod.exBot()
class MariConsumer(AsyncWebsocketConsumer):
    async def connect(self):
        # 그룹에 추가
        await self.channel_layer.group_add("chat", self.channel_name)
        await self.accept()

    async def disconnect(self, close_code):
        # 그룹에서 제거
        await self.channel_layer.group_discard("chat", self.channel_name)

    # 이 메서드는 그룹으로부터 메시지를 받을 때 호출됩니다.
    async def receive(self, text_data):
      datas = json.loads(text_data)
      datamessages = []
      data_type = ""
      for data in datas:
        data_message = {"role":"","content":""}
        if data_type == "BOT":
          if data["type"] == "BOT":
              data_message["role"] = "assistant"
              data_message["content"] += f"\n{data['message']}"
          else:
              datamessages.append(data_message)
              data_type = "USER"
              data_message["role"] = "user"
              data_message["content"] = data["message"]
        else:
          if data["type"] == "USER":
              data_message["role"] = "user"
              data_message["content"] += f"\n{data['message']}"
          else:
              datamessages.append(data_message)
              data_type = "BOT"
              data_message["role"] = "assistant"
              data_message["content"] = data["message"]

      message = {"messages":datamessages,"num":1}
      try:
        chat_ipt = chatgpt.version1(message)
        await self.send(text_data=json.dumps({
          'message': chat_ipt["output"][0],
          "type" : "BOT",
        }))    
      except:
        await self.send(text_data = json.dumps({
            "message" : "오류가 발생했습니다",
            "type" : "BOT",
        }))
