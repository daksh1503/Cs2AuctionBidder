# Deployment Guide: EC2 + Supabase + Upstash

Complete setup guide for deploying the Auction Platform backend to AWS EC2 with Supabase (PostgreSQL) and Upstash (Redis).

## 📋 Overview

**Stack:**
- **Web Service**: AWS EC2 (t2.micro - Free Tier for 1 year)
- **PostgreSQL**: Supabase (Free Tier)
- **Redis**: Upstash (Free Tier)

**Cost**: $0/month (Free for 1 year on EC2, free tiers for databases)

---

## 🚀 Quick Setup Guide

### Prerequisites
- AWS account (free tier eligible)
- GitHub account (for code repository)
- Supabase account (free)
- Upstash account (free)

### Quick Steps
1. [Set up Supabase](#step-1-set-up-supabase-postgresql) (5 minutes)
2. [Set up Upstash](#step-2-set-up-upstash-redis) (3 minutes)
3. [Launch EC2 Instance](#step-3-set-up-ec2-instance) (10 minutes)
4. [Configure Environment](#step-4-configure-environment-variables) (5 minutes)
5. [Deploy Application](#step-5-deploy-to-ec2) (10 minutes)

**Total Time**: ~30 minutes

---

## 📝 Detailed Setup Instructions

### Step 1: Set Up Supabase (PostgreSQL)

1. **Sign up**: Go to [supabase.com](https://supabase.com) and create an account

2. **Create Project**:
   - Click "New Project"
   - Project name: `auction-platform`
   - Database password: **Choose a strong password** (save this!)
   - Region: Choose closest to your EC2 region
   - Wait for project to be created (~2 minutes)

3. **Get Connection Details**:
   - Go to **Settings** → **Database**
   - Copy the following:
     - **Host**: `db.xxxxx.supabase.co`
     - **Port**: `5432` (or `6543` for connection pooling)
     - **Database name**: `postgres`
     - **User**: `postgres`
     - **Password**: (the one you set during project creation)

4. **Run Database Migrations**:
   - Go to **SQL Editor** in Supabase dashboard
   - Click "New Query"
   - Copy the contents of `backend/internal/database/migrations/001_init.sql`
   - Paste and click "Run"
   - Verify tables are created (check Table Editor)

**Save these credentials** - you'll need them for Step 4!

---

### Step 2: Set Up Upstash (Redis)

1. **Sign up**: Go to [upstash.com](https://upstash.com) and create an account

2. **Create Redis Database**:
   - Click "Create Database"
   - Name: `auction-redis`
   - Type: **Regional** (or Global for better performance)
   - Region: Choose closest to your EC2 region
   - Click "Create"

3. **Get Connection Details**:
   - After creation, you'll see connection details
   - Copy the following:
     - **Endpoint**: `xxxxx.upstash.io`
     - **Port**: `6379` (or the REST API port)
     - **Password**: (auto-generated, copy it)

**Note**: Upstash uses TLS. Your Redis client should support TLS connections.

**Save these credentials** - you'll need them for Step 4!

---

### Step 3: Set Up EC2 Instance

#### 3.1 Launch EC2 Instance

1. **Go to AWS Console** → **EC2** → **Launch Instance**

2. **Configure Instance**:
   - **Name**: `auction-backend`
   - **AMI**: Amazon Linux 2023 (or Ubuntu 22.04)
   - **Instance type**: `t2.micro` (Free Tier eligible)
   - **Key pair**: Create new or use existing (download `.pem` file)
   - **Network settings**: 
     - Allow SSH (port 22) from your IP
     - Allow HTTP (port 8080) from anywhere (0.0.0.0/0)
   - **Storage**: 8GB (free tier)

3. **Launch Instance** and wait for it to be running

4. **Get Public IP**: Note the public IPv4 address

#### 3.2 Connect to EC2

```bash
# Make key file executable
chmod 400 your-key.pem

# Connect (Amazon Linux)
ssh -i your-key.pem ec2-user@your-ec2-ip

# Or for Ubuntu
ssh -i your-key.pem ubuntu@your-ec2-ip
```

#### 3.3 Install Docker on EC2

**For Amazon Linux 2023:**
```bash
sudo yum update -y
sudo yum install docker -y
sudo systemctl start docker
sudo systemctl enable docker
sudo usermod -aG docker ec2-user

# Log out and back in for group changes
exit
# Then SSH back in
```

**For Ubuntu:**
```bash
sudo apt update
sudo apt install docker.io -y
sudo systemctl start docker
sudo systemctl enable docker
sudo usermod -aG docker ubuntu

# Log out and back in
exit
```

**Verify Docker:**
```bash
docker --version
```

#### 3.4 Install Git (if not present)

**Amazon Linux:**
```bash
sudo yum install git -y
```

**Ubuntu:**
```bash
sudo apt install git -y
```

---

### Step 4: Configure Environment Variables

#### 4.1 Generate JWT Secret

On your local machine:
```bash
openssl rand -hex 32
```

Save this output - you'll need it for `JWT_SECRET`.

#### 4.2 Create Environment File

On your EC2 instance, create a `.env` file:

```bash
cd ~
nano .env
```

Paste the following template and fill in your values:

```bash
# Server Configuration
PORT=8080
ENV=production

# Supabase PostgreSQL Configuration
DB_HOST=db.xxxxx.supabase.co
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_supabase_password_here
DB_NAME=postgres
DB_SSLMODE=require

# Upstash Redis Configuration
REDIS_HOST=xxxxx.upstash.io
REDIS_PORT=6379
REDIS_PASSWORD=your_upstash_password_here
REDIS_DB=0

# JWT Configuration
JWT_SECRET=your_generated_jwt_secret_here
JWT_EXPIRY_HOURS=24

# CORS Configuration
CORS_ALLOWED_ORIGINS=http://your-ec2-ip:8080,https://yourdomain.com

# Stripe Configuration (optional)
STRIPE_SECRET_KEY=
STRIPE_WEBHOOK_SECRET=

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW_SECONDS=60
```

**Important**: Replace all placeholder values with your actual credentials!

Save and exit: `Ctrl+X`, then `Y`, then `Enter`

---

### Step 5: Deploy to EC2

#### 5.1 Clone Your Repository

```bash
cd ~
git clone https://github.com/yourusername/AuctionProject.git
cd AuctionProject/backend
```

#### 5.2 Build Docker Image

```bash
docker build -t auction-backend .
```

#### 5.3 Run Container

```bash
docker run -d \
  --name auction-backend \
  --restart unless-stopped \
  -p 8080:8080 \
  --env-file ~/.env \
  auction-backend
```

#### 5.4 Verify Deployment

```bash
# Check if container is running
docker ps

# Check logs
docker logs auction-backend

# Test health endpoint
curl http://localhost:8080/health
```

You should see:
```json
{"status":"ok","service":"auction-backend"}
```

---

## 🔧 Updating Your Application

When you make code changes:

```bash
cd ~/AuctionProject/backend

# Pull latest changes
git pull

# Rebuild image
docker build -t auction-backend .

# Stop and remove old container
docker stop auction-backend
docker rm auction-backend

# Run new container
docker run -d \
  --name auction-backend \
  --restart unless-stopped \
  -p 8080:8080 \
  --env-file ~/.env \
  auction-backend
```

---

## 🐛 Troubleshooting

### Container won't start
```bash
# Check logs
docker logs auction-backend

# Common issues:
# - Wrong database credentials
# - Redis connection failed
# - Port 8080 already in use
```

### Database connection failed
- Verify Supabase credentials in `.env`
- Check if `DB_SSLMODE=require` is set
- Verify Supabase project is active
- Check EC2 security group allows outbound connections

### Redis connection failed
- Verify Upstash credentials in `.env`
- Check if Upstash database is active
- Verify TLS is enabled (Upstash requires TLS)
- Check Redis client supports TLS

### Can't access from browser
- Verify EC2 security group allows inbound on port 8080
- Check if container is running: `docker ps`
- Verify app is listening: `curl http://localhost:8080/health`

---

## 🔒 Security Checklist

- [ ] Use strong passwords for Supabase
- [ ] Set strong JWT_SECRET (use `openssl rand -hex 32`)
- [ ] Enable SSL for database (`DB_SSLMODE=require`)
- [ ] Configure EC2 security group (only allow necessary ports)
- [ ] Don't commit `.env` to GitHub (add to `.gitignore`)
- [ ] Use environment variables, not hardcoded values
- [ ] Regularly update dependencies
- [ ] Set up CloudWatch logs for monitoring (optional)

---

## 📊 Monitoring & Maintenance

### View Logs
```bash
# Real-time logs
docker logs -f auction-backend

# Last 100 lines
docker logs --tail 100 auction-backend
```

### Restart Service
```bash
docker restart auction-backend
```

### Check Resource Usage
```bash
# Docker stats
docker stats auction-backend

# System resources
htop  # or top
```

### Database Monitoring
- **Supabase**: Check dashboard → Database → Usage
- **Upstash**: Check dashboard → Database → Metrics

---

## 🌐 Setting Up Custom Domain (Optional)

1. **Point domain to EC2 IP**:
   - Add A record: `@` → `your-ec2-ip`
   - Add A record: `www` → `your-ec2-ip`

2. **Update CORS in `.env`**:
   ```bash
   CORS_ALLOWED_ORIGINS=https://yourdomain.com,https://www.yourdomain.com
   ```

3. **Restart container**:
   ```bash
   docker restart auction-backend
   ```

4. **Set up HTTPS** (recommended):
   - Use Cloudflare (free SSL)
   - Or AWS Certificate Manager + Application Load Balancer

---

## 💰 Cost Breakdown

| Service | Tier | Monthly Cost |
|---------|------|--------------|
| EC2 (t2.micro) | Free Tier | $0 (first year) |
| Supabase | Free Tier | $0 (500MB, 2GB bandwidth) |
| Upstash | Free Tier | $0 (10K commands/day, 256MB) |
| **Total** | | **$0/month** |

After EC2 free tier expires: ~$8-10/month for t2.micro instance.

---

## 📚 Quick Reference Commands

```bash
# SSH into EC2
ssh -i your-key.pem ec2-user@your-ec2-ip

# View running containers
docker ps

# View logs
docker logs auction-backend

# Restart container
docker restart auction-backend

# Stop container
docker stop auction-backend

# Start container
docker start auction-backend

# Remove container
docker rm auction-backend

# Test API
curl http://your-ec2-ip:8080/health

# Update application
cd ~/AuctionProject/backend
git pull
docker build -t auction-backend .
docker stop auction-backend && docker rm auction-backend
docker run -d --name auction-backend --restart unless-stopped -p 8080:8080 --env-file ~/.env auction-backend
```

---

## 🎯 Next Steps

1. **Set up CI/CD** (GitHub Actions) for automatic deployments
2. **Add monitoring** (CloudWatch, DataDog, etc.)
3. **Set up backups** for Supabase database
4. **Configure domain** and SSL certificate
5. **Set up staging environment** for testing
6. **Add health check endpoints** for monitoring
7. **Implement logging** to CloudWatch or external service

---

## 📞 Support Resources

- **Supabase Docs**: https://supabase.com/docs
- **Upstash Docs**: https://docs.upstash.com
- **AWS EC2 Docs**: https://docs.aws.amazon.com/ec2
- **Docker Docs**: https://docs.docker.com

---

## ✅ Deployment Checklist

- [ ] Supabase project created and migrations run
- [ ] Upstash Redis database created
- [ ] EC2 instance launched and configured
- [ ] Docker installed on EC2
- [ ] Environment variables configured in `.env`
- [ ] Application built and deployed
- [ ] Health endpoint responding
- [ ] Database connection verified
- [ ] Redis connection verified
- [ ] Security group configured correctly
- [ ] Domain configured (optional)
- [ ] SSL certificate set up (optional)

---

**Last Updated**: 2024
**Maintained by**: Your Name

