FROM python:3.12-slim

WORKDIR /app

COPY python_service/requirements.txt ./python_service/requirements.txt
RUN pip install --no-cache-dir -r python_service/requirements.txt

COPY python_service ./python_service

EXPOSE 5001

CMD ["uvicorn", "python_service.main:app", "--host", "0.0.0.0", "--port", "5001"]
