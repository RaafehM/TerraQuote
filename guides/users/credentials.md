# Cloud Provider Credentials Setup

This guide explains how to generate and configure credentials for AWS, Azure, and GCP to enable terraquote's pricing data synchronization.

## Overview

terraquote needs credentials to sync pricing data from cloud provider APIs. The requirements vary by provider:

- **AWS**: Requires IAM credentials with Pricing API access
- **Azure**: No credentials required (public API), but optional for future features
- **GCP**: Requires service account or user credentials with Cloud Billing API access

## AWS (Amazon Web Services)

### Required Permissions

Your AWS credentials need access to the **AWS Pricing API**. This API is only available in specific regions (`us-east-1` or `ap-south-1`).

**Minimum IAM Policy:**
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "pricing:GetProducts",
        "pricing:DescribeServices"
      ],
      "Resource": "*"
    }
  ]
}
```

### Step-by-Step Setup

#### 1. Create an IAM User

1. Log in to the [AWS Console](https://console.aws.amazon.com/)
2. Navigate to **IAM** → **Users** → **Add users**
3. Enter a username (e.g., `terraquote-pricing`)
4. Select **Provide user access to the AWS Management Console** only if you need console access (not required for API access)

#### 2. Attach Permissions

1. Choose **Attach policies directly**
2. Click **Create policy**
3. Switch to the **JSON** tab and paste the policy above
4. Name the policy (e.g., `TerraQuotePricingAccess`)
5. Click **Create policy**
6. Return to user creation and attach the newly created policy

#### 3. Create Access Keys

1. After creating the user, go to the **Security credentials** tab
2. Scroll to **Access keys** section
3. Click **Create access key**
4. Choose **Application running outside AWS** (for local/CI use)
5. Click **Create access key**
6. **Important:** Copy both values immediately:
   - **Access Key ID** (starts with `AKIA...`)
   - **Secret Access Key** (shown only once - save it securely!)

#### 4. Configure Credentials

Choose one of these methods:

**Option A: Environment Variables (Recommended for CI/CD)**
```bash
export AWS_ACCESS_KEY_ID="AKIAIOSFODNN7EXAMPLE"
export AWS_SECRET_ACCESS_KEY="wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
export AWS_REGION="us-east-1"  # Optional, defaults to us-east-1
```

**Option B: AWS Credentials File (Recommended for Local Development)**
```bash
# Create credentials file
mkdir -p ~/.aws
cat > ~/.aws/credentials << EOF
[default]
aws_access_key_id = AKIAIOSFODNN7EXAMPLE
aws_secret_access_key = wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
EOF

# Create config file
cat > ~/.aws/config << EOF
[default]
region = us-east-1
EOF
```

**Option C: Named Profile**
```bash
# In ~/.aws/credentials
[terraquote]
aws_access_key_id = AKIAIOSFODNN7EXAMPLE
aws_secret_access_key = wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY

# In ~/.aws/config
[profile terraquote]
region = us-east-1
```

Then use: `export AWS_PROFILE=terraquote`

### Verify AWS Credentials

```bash
# Test AWS credentials
aws sts get-caller-identity

# Test pricing API access
aws pricing get-products --service-code AmazonEC2 --region us-east-1 --max-results 1
```

### Important Caveats

- **Region Limitation**: The AWS Pricing API only works in `us-east-1` and `ap-south-1` regions. terraquote defaults to `us-east-1`.
- **Rate Limits**: AWS Pricing API has rate limits. terraquote includes automatic throttling, but initial syncs may take time.
- **Cost**: The Pricing API itself is free, but you may incur data transfer costs for large syncs.

---

## Azure

### No Authentication Required (Default)

The Azure Retail Prices API is **public and does not require authentication**. terraquote works with Azure pricing without any credentials.

**No setup needed!** You can sync Azure pricing immediately:

```bash
terraquote pricing sync --providers azure
```

### Optional: Service Principal (For Future Features)

If you want to set up credentials for potential future authenticated features:

#### 1. Install Azure CLI

```bash
# macOS
brew install azure-cli

# Linux
curl -sL https://aka.ms/InstallAzureCLIDeb | sudo bash

# Windows
# Download from https://aka.ms/installazurecliwindows
```

#### 2. Login and Create Service Principal

```bash
# Login to Azure
az login

# Get your subscription ID
az account show --query id -o tsv

# Create service principal (replace YOUR_SUBSCRIPTION_ID)
az ad sp create-for-rbac --name terraquote-pricing \
  --role "Reader" \
  --scopes /subscriptions/YOUR_SUBSCRIPTION_ID
```

#### 3. Save the Output

The command returns JSON with your credentials:
```json
{
  "appId": "your-client-id",
  "password": "your-client-secret",
  "tenant": "your-tenant-id"
}
```

#### 4. Configure Environment Variables

```bash
export AZURE_TENANT_ID="your-tenant-id"
export AZURE_CLIENT_ID="your-client-id"
export AZURE_CLIENT_SECRET="your-client-secret"
```

### Verify Azure Access

```bash
# Test Azure API (no auth required)
curl "https://prices.azure.com/api/retail/prices?$filter=serviceName eq 'Virtual Machines'&$top=1"
```

### Important Caveats

- **Public API**: No credentials needed for current functionality
- **Rate Limits**: Azure's public API has rate limits, but they're generous for normal use
- **Data Freshness**: Public API may have slight delays in price updates compared to authenticated APIs

---

## GCP (Google Cloud Platform)

### Required Permissions

Your GCP credentials need access to the **Cloud Billing Catalog API**.

**Required IAM Role:**
- `roles/cloudbilling.catalogViewer` (recommended)
- Or custom role with permission: `cloudbilling.catalog.getPricingInfo`

### Step-by-Step Setup

#### Method 1: Service Account (Recommended for CI/CD and Production)

##### 1. Enable Cloud Billing API

```bash
# Set your project ID
export GCP_PROJECT_ID="your-project-id"

# Enable the API
gcloud services enable cloudbilling.googleapis.com --project=$GCP_PROJECT_ID
```

##### 2. Create a Service Account

```bash
# Create service account
gcloud iam service-accounts create terraquote-pricing \
  --display-name="TerraQuote Pricing Service Account" \
  --project=$GCP_PROJECT_ID
```

##### 3. Grant Required Permissions

```bash
# Grant Cloud Billing Catalog Viewer role
gcloud projects add-iam-policy-binding $GCP_PROJECT_ID \
  --member="serviceAccount:terraquote-pricing@${GCP_PROJECT_ID}.iam.gserviceaccount.com" \
  --role="roles/cloudbilling.catalogViewer"
```

##### 4. Create and Download Service Account Key

```bash
# Create key file
gcloud iam service-accounts keys create terraquote-key.json \
  --iam-account=terraquote-pricing@${GCP_PROJECT_ID}.iam.gserviceaccount.com \
  --project=$GCP_PROJECT_ID
```

##### 5. Configure Credentials

**Option A: Environment Variable (Recommended)**
```bash
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/terraquote-key.json"
export GCP_PROJECT_ID="your-project-id"
```

**Option B: Default Location**
```bash
# Move key to default location (macOS/Linux)
mkdir -p ~/.config/gcloud
mv terraquote-key.json ~/.config/gcloud/application_default_credentials.json
export GCP_PROJECT_ID="your-project-id"
```

#### Method 2: Application Default Credentials (For Local Development)

##### 1. Install gcloud CLI

```bash
# macOS
brew install google-cloud-sdk

# Linux
curl https://sdk.cloud.google.com | bash
exec -l $SHELL

# Windows
# Download from https://cloud.google.com/sdk/docs/install
```

##### 2. Authenticate

```bash
# Login
gcloud auth login

# Set application default credentials
gcloud auth application-default login

# Set your project
gcloud config set project YOUR_PROJECT_ID
```

##### 3. Set Project ID

```bash
export GCP_PROJECT_ID="your-project-id"
```

#### Method 3: Compute Engine / Cloud Run (Automatic)

If running terraquote on GCP infrastructure (Compute Engine, Cloud Run, GKE):

1. The service automatically uses the attached service account
2. Ensure the service account has `roles/cloudbilling.catalogViewer` role
3. Set `GCP_PROJECT_ID` environment variable

### Verify GCP Credentials

```bash
# Test GCP authentication
gcloud auth application-default print-access-token

# Verify project is set
gcloud config get-value project

# Test Cloud Billing API (optional - requires billing account)
gcloud billing accounts list
```

### Important Caveats

- **Project ID Required**: You must set `GCP_PROJECT_ID` environment variable - it's not automatically detected
- **Billing Account**: While not strictly required for the Catalog API, having a billing account linked to your project ensures access to all pricing data
- **API Enablement**: The Cloud Billing API must be enabled on your project (see step 1 above)
- **Service Account Keys**: Keep service account keys secure - they provide full access to your project

---

## Complete Setup Example

For all three providers, set up credentials like this:

```bash
# AWS
export AWS_ACCESS_KEY_ID="AKIA..."
export AWS_SECRET_ACCESS_KEY="..."
export AWS_REGION="us-east-1"

# Azure (optional - not required for public API)
# export AZURE_TENANT_ID="..."
# export AZURE_CLIENT_ID="..."
# export AZURE_CLIENT_SECRET="..."

# GCP
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account-key.json"
export GCP_PROJECT_ID="your-project-id"
```

## Testing Your Setup

After configuring credentials, test with terraquote:

```bash
# Test individual providers
terraquote pricing sync --providers aws --verbose
terraquote pricing sync --providers azure --verbose
terraquote pricing sync --providers gcp --verbose

# Or sync all at once
terraquote pricing sync --providers aws,azure,gcp --verbose

# Check sync status
terraquote pricing status
```

## Security Best Practices

### General Guidelines

1. **Never commit credentials to version control**
   - Add credential files to `.gitignore`
   - Use environment variables or secret management systems
   - Never share credentials in chat, email, or documentation

2. **Use least privilege**
   - Grant only the minimum permissions required
   - Regularly review and audit access
   - Use separate credentials for different environments

3. **Rotate credentials regularly**
   - Rotate AWS access keys every 90 days
   - Rotate GCP service account keys every 90-180 days
   - Monitor for unauthorized access

### For CI/CD Pipelines

1. **Use secret management**
   - GitHub: GitHub Secrets
   - GitLab: CI/CD Variables (masked)
   - Azure DevOps: Variable Groups (secret)
   - Bitbucket: Repository Variables (secured)
   - Jenkins: Credentials Plugin

2. **Prefer IAM roles over access keys**
   - AWS: Use IAM roles for EC2/ECS/Lambda
   - GCP: Use Workload Identity or service accounts
   - Azure: Use Managed Identity

3. **Limit scope**
   - Use separate service accounts/users for CI/CD
   - Restrict to specific projects/accounts
   - Use temporary credentials when possible

### Example: GitHub Actions

```yaml
- name: Sync Pricing Data
  env:
    AWS_ACCESS_KEY_ID: ${{ secrets.AWS_ACCESS_KEY_ID }}
    AWS_SECRET_ACCESS_KEY: ${{ secrets.AWS_SECRET_ACCESS_KEY }}
    GCP_PROJECT_ID: ${{ secrets.GCP_PROJECT_ID }}
    GOOGLE_APPLICATION_CREDENTIALS: ${{ secrets.GCP_SA_KEY }}
  run: |
    terraquote pricing sync --providers aws,gcp
```

## Troubleshooting

### AWS Issues

**Error: "Unable to locate credentials"**
- Check that `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` are set
- Verify `~/.aws/credentials` file exists and has correct format
- Ensure `AWS_PROFILE` matches a profile in your credentials file

**Error: "Access Denied" or "User is not authorized"**
- Verify IAM user has `pricing:GetProducts` permission
- Check that the policy is attached to the user
- Ensure you're using the correct access key for the user

**Error: "Invalid region"**
- AWS Pricing API only works in `us-east-1` or `ap-south-1`
- Set `AWS_REGION=us-east-1` or use `--region us-east-1` flag

**Error: "Rate limit exceeded"**
- terraquote includes automatic throttling
- Wait a few minutes and retry
- Consider using `--incremental` flag for faster refreshes

### Azure Issues

**No errors expected** - Azure's public API doesn't require authentication.

If you're setting up optional credentials:
- Verify service principal has "Reader" role on subscription
- Check that `AZURE_TENANT_ID`, `AZURE_CLIENT_ID`, and `AZURE_CLIENT_SECRET` are all set
- Ensure Azure CLI is authenticated: `az account show`

### GCP Issues

**Error: "project ID is required"**
- Set `GCP_PROJECT_ID` environment variable
- Verify project ID is correct: `gcloud config get-value project`

**Error: "Permission denied" or "403 Forbidden"**
- Verify service account has `roles/cloudbilling.catalogViewer` role
- Check that Cloud Billing API is enabled: `gcloud services list --enabled`
- Ensure you're using the correct service account key

**Error: "API not enabled"**
- Enable Cloud Billing API: `gcloud services enable cloudbilling.googleapis.com`
- Wait a few minutes for API to activate

**Error: "Invalid credentials"**
- Verify `GOOGLE_APPLICATION_CREDENTIALS` points to valid JSON file
- Check service account key hasn't been deleted or rotated
- Try regenerating the key: `gcloud iam service-accounts keys create ...`

## Next Steps

After setting up credentials:

1. **Sync pricing data**: See [Initial Sync](pricing-cache/initial-sync.md)
2. **Run your first estimate**: See [Getting Started](getting-started.md)
3. **Set up CI/CD**: See [CI/CD Integration Guides](ci-cd/README.md)

## Additional Resources

- [AWS IAM Best Practices](https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html)
- [GCP Service Accounts](https://cloud.google.com/iam/docs/service-accounts)
- [Azure Service Principals](https://docs.microsoft.com/en-us/azure/active-directory/develop/app-objects-and-service-principals)
