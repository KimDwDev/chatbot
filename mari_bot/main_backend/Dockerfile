FROM python:3.10.12

RUN mkdir -p /app/websockets/
WORKDIR /app/websockets

RUN apt-get update && apt-get install -y \
    gcc \
    python3-dev \
    libpq-dev \
    zlib1g-dev \
    libjpeg-dev \
    libc6-dev \
 && apt-get clean \
 && rm -rf /var/lib/apt/lists/*


COPY ./requirements.txt .
RUN pip install --upgrade pip \
&& pip install -r requirements.txt

COPY . .
# 환경 변수 설정
ENV PYTHONDONTWRITEBYTECODE 1
ENV PYTHONUNBUFFERED 1

EXPOSE 8000