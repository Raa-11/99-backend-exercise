# Base image official Python 3.11
FROM python:3.11-slim

# Set working directory
WORKDIR /app

# Copy dependencies file
COPY python-libs.txt .

# Install dependencies
RUN pip install --no-cache-dir -r python-libs.txt

# Copy source code
COPY . .

# Expose port
ENV APP_PORT=6000
EXPOSE $APP_PORT

# Run the Tornado app
CMD ["python", "listing_service.py"]
