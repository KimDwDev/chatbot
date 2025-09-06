from django.conf import settings
from dotenv import load_dotenv
import os 
import openai
import json

load_dotenv()
openai.api_key = os.environ.get("OPENAI_API_KEY")
# v1은 fewshot, v2는 functioncall로 일단 작업하겠습니다. 
class MainSystem():

    def __init__(self):
        self.messages = []
        self.model = ""
        self.function = []
        self.userprompt = []
        self.n = 0

    # message,num을 받음
    def version1(self,data,temperature=0.6):
        output_list = []
        num = data['num']
        mes = data['messages']

        ms_box = self.messages[:]
        # 추가적인 프롬프트 
        try:
            plusText =data["allText"]
            for text in plusText:
                ms_box.append(text)
        except:
            pass
        ms_box.extend(mes)
        for i in range(num):
            response = openai.ChatCompletion.create(
                model = self.model,
                messages = ms_box,
                temperature = temperature)
            res = response.choices[0].message.content
            output_list.append(res)
        return {"output":output_list}
    
    def version2(self,data,functions_call,temperature=0.6):
        output_list = []
        num = data['num']
        mes = data['message']
        message_box = self.userprompt.insert(self.n,mes)
        add_message = "\n".join(message_box)
        ms_box = self.messages.copy()
        ms_box.append(add_message)
        
        for i in range(num):
            response = openai.ChatCompletion.create(
                model = self.model,
                messages = ms_box,
                functions =self.function,
                functions_call = functions_call,
            )

            res = json.loads(response["choices"][0]["message"]['function_call']['arguments'])
            output_list.append(res)

        return {'output':output_list}



        