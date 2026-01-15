# Resource Handlers Reference

This document provides a comprehensive list of all implemented resource handlers in terraquote, organized by cloud provider. Each handler section includes information about what the handler does, what attributes it requires, and any special considerations for usage.

## Table of Contents

- [Overview](#overview)
- [AWS Handlers](#aws-handlers)
- [Azure Handlers](#azure-handlers)
- [GCP Handlers](#gcp-handlers)
- [Handler Requirements](#handler-requirements)
- [Usage-Based Cost Modeling](#usage-based-cost-modeling)

## Overview

Resource handlers are responsible for estimating costs for specific Terraform resource types. Each handler:

1. Extracts relevant attributes from Terraform resource configurations
2. Looks up pricing data from the pricing engine
3. Calculates monthly cost estimates
4. Returns estimates with confidence levels

Handlers automatically extract region/location information from resource attributes or provider configuration. Most handlers require specific attributes to function properly.

## AWS Handlers

### Compute Services

#### EC2 Instances
- **Resource Type:** `aws_instance`
- **Required Attributes:** `instance_type`
- **Optional Attributes:** `region`, `availability_zone`, `ami`, `user_data`
- **How It Works:** Extracts instance type and region, looks up EC2 pricing. Automatically detects OS (Linux/Windows) from AMI or user_data. Defaults to Linux if not specified.
- **Notes:** Supports hourly to monthly conversion. Region can be extracted from availability_zone.

#### EC2 Fleet
- **Resource Type:** `aws_ec2_fleet`
- **Required Attributes:** Fleet configuration with instance specifications
- **How It Works:** Estimates cost based on fleet launch template and target capacity.

#### Spot Instances
- **Resource Type:** `aws_spot_instance_request`
- **Required Attributes:** `instance_type`, `spot_price`
- **How It Works:** Uses spot pricing when available, falls back to on-demand pricing.

#### ECS Services
- **Resource Types:** `aws_ecs_cluster`, `aws_ecs_service`, `aws_ecs_task_definition`
- **Required Attributes:** Task definition with CPU/memory, service configuration
- **How It Works:** Estimates cost based on Fargate or EC2 launch type, CPU/memory allocation.

#### Fargate
- **Resource Type:** `aws_ecs_fargate`
- **Required Attributes:** CPU and memory allocation
- **How It Works:** Calculates cost based on vCPU and memory GB-hours.

#### Batch
- **Resource Types:** `aws_batch_compute_environment`, `aws_batch_job_queue`
- **Required Attributes:** Compute environment type, instance types
- **How It Works:** Estimates cost based on compute environment configuration.

#### Lightsail
- **Resource Types:** `aws_lightsail_instance`, `aws_lightsail_database`
- **Required Attributes:** Instance bundle or database bundle
- **How It Works:** Uses Lightsail bundle pricing.

### Storage Services

#### S3
- **Resource Type:** `aws_s3_bucket`
- **Required Attributes:** `region` (optional)
- **Usage Cost Keys:** `storage_gb`, `put_requests`, `get_requests`, `data_transfer_gb`
- **How It Works:** Requires usage profile for accurate estimation. Base cost is $0; actual costs depend on storage size, requests, and data transfer.
- **Notes:** Use `--usage-profile` or `--usage-file` to provide storage and request volumes.

#### EBS Volumes
- **Resource Type:** `aws_ebs_volume`
- **Required Attributes:** `size`, `type`, `region`
- **How It Works:** Calculates cost based on volume size (GB) and type (gp3, gp2, io1, etc.).

#### EBS Snapshots
- **Resource Type:** `aws_ebs_snapshot`
- **Required Attributes:** Source volume size
- **How It Works:** Estimates snapshot storage cost.

#### EFS
- **Resource Type:** `aws_efs_file_system`
- **Required Attributes:** `performance_mode`, `throughput_mode`
- **Usage Cost Keys:** `storage_gb`
- **How It Works:** Base cost for file system, plus storage costs via usage profile.

#### FSx
- **Resource Types:** `aws_fsx_lustre_file_system`, `aws_fsx_windows_file_system`, `aws_fsx_ontap_file_system`, `aws_fsx_openzfs_file_system`
- **Required Attributes:** Storage capacity, deployment type
- **How It Works:** Estimates cost based on storage capacity and performance tier.

#### Glacier
- **Resource Type:** `aws_glacier_vault`
- **Usage Cost Keys:** `storage_gb`, `retrieval_gb`
- **How It Works:** Requires usage profile for storage and retrieval volumes.

### Database Services

#### RDS
- **Resource Types:** `aws_db_instance`, `aws_rds_cluster`, `aws_rds_cluster_instance`
- **Required Attributes:** `instance_class`, `engine`, `allocated_storage`, `region`
- **How It Works:** Looks up RDS pricing for instance class and engine type. Includes storage costs.

#### DynamoDB
- **Resource Types:** `aws_dynamodb_table`, `aws_dynamodb_global_table`
- **Required Attributes:** `billing_mode` (on-demand or provisioned)
- **Usage Cost Keys:** `read_capacity_units`, `write_capacity_units`, `storage_gb`
- **How It Works:** For provisioned capacity, uses read/write units. For on-demand, requires usage profile.

#### ElastiCache
- **Resource Types:** `aws_elasticache_cluster`, `aws_elasticache_replication_group`
- **Required Attributes:** `node_type`, `engine`, `num_cache_nodes`
- **How It Works:** Estimates cost based on node type and count.

#### Redshift
- **Resource Type:** `aws_redshift_cluster`
- **Required Attributes:** `node_type`, `number_of_nodes`
- **How It Works:** Calculates cost based on node type and cluster size.

#### DocumentDB
- **Resource Types:** `aws_docdb_cluster`, `aws_docdb_cluster_instance`
- **Required Attributes:** `instance_class`, `cluster_instances`
- **How It Works:** Estimates cost based on instance class and count.

#### Neptune
- **Resource Types:** `aws_neptune_cluster`, `aws_neptune_cluster_instance`
- **Required Attributes:** `instance_class`
- **How It Works:** Calculates cost based on instance class.

#### OpenSearch
- **Resource Type:** `aws_opensearch_domain`
- **Required Attributes:** `cluster_config.instance_type`, `cluster_config.instance_count`
- **How It Works:** Estimates cost based on instance type and count.

### Serverless Services

#### Lambda
- **Resource Type:** `aws_lambda_function`
- **Required Attributes:** `memory_size` (defaults to 128MB)
- **Usage Cost Keys:** `invocations`, `duration_gb_seconds`
- **How It Works:** Base cost estimate from memory allocation. Accurate costs require usage profile with invocation count and duration.
- **Notes:** Use `--usage-profile` for accurate estimation of invocation-based costs.

#### Step Functions
- **Resource Type:** `aws_sfn_state_machine`
- **Usage Cost Keys:** `state_transitions`
- **How It Works:** Requires usage profile for state transition counts.

#### EventBridge
- **Resource Types:** `aws_cloudwatch_event_rule`, `aws_cloudwatch_event_bus`
- **Usage Cost Keys:** `custom_events`
- **How It Works:** Base cost for rules, custom events require usage profile.

### Messaging & Integration

#### SNS
- **Resource Type:** `aws_sns_topic`
- **Usage Cost Keys:** `notifications`
- **How It Works:** Base cost is $0; actual costs depend on notification volume.

#### SQS
- **Resource Type:** `aws_sqs_queue`
- **Usage Cost Keys:** `requests`
- **How It Works:** Requires usage profile for request volume.

#### Kinesis
- **Resource Types:** `aws_kinesis_stream`, `aws_kinesis_firehose_delivery_stream`, `aws_kinesis_analytics_application`
- **Required Attributes:** `shard_count` (for streams)
- **Usage Cost Keys:** `put_records`, `data_in_gb`
- **How It Works:** Base cost for shards, plus usage-based costs.

#### MQ
- **Resource Type:** `aws_mq_broker`
- **Required Attributes:** `instance_type`, `deployment_mode`
- **How It Works:** Estimates cost based on broker instance type.

#### MSK
- **Resource Type:** `aws_msk_cluster`
- **Required Attributes:** `broker_node_group_info.instance_type`, `broker_node_group_info.ebs_volume_size`
- **How It Works:** Calculates cost based on broker nodes and storage.

#### AppSync
- **Resource Types:** `aws_appsync_graphql_api`, `aws_appsync_resolver`
- **Usage Cost Keys:** `requests`
- **How It Works:** Requires usage profile for request volume.

### Container Services

#### EKS
- **Resource Types:** `aws_eks_cluster`, `aws_eks_node_group`, `aws_eks_fargate_profile`
- **Required Attributes:** Node group instance types, Fargate profile configuration
- **How It Works:** Estimates cost for control plane, node groups, and Fargate profiles.

#### ECR
- **Resource Types:** `aws_ecr_repository`, `aws_ecr_lifecycle_policy`
- **Usage Cost Keys:** `storage_gb`
- **How It Works:** Base cost is $0; storage costs require usage profile.

### Networking

#### ELB/ALB/NLB
- **Resource Types:** `aws_elb`, `aws_lb`, `aws_alb`
- **Required Attributes:** `load_balancer_type`
- **Usage Cost Keys:** `lcus` (for ALB/NLB)
- **How It Works:** Base cost for load balancer, LCU costs require usage profile.

#### CloudFront
- **Resource Type:** `aws_cloudfront_distribution`
- **Usage Cost Keys:** `data_transfer_gb`, `requests`
- **How It Works:** Requires usage profile for data transfer and request volumes.

#### NAT Gateway
- **Resource Type:** `aws_nat_gateway`
- **Usage Cost Keys:** `data_processed_gb`
- **How It Works:** Base hourly cost plus data processing costs via usage profile.

#### VPC Endpoints
- **Resource Type:** `aws_vpc_endpoint`
- **Required Attributes:** `vpc_endpoint_type`
- **Usage Cost Keys:** `data_processed_gb`
- **How It Works:** Base cost plus data processing.

#### API Gateway
- **Resource Types:** `aws_api_gateway_rest_api`, `aws_apigatewayv2_api`, `aws_api_gateway_stage`
- **Usage Cost Keys:** `requests`
- **How It Works:** Requires usage profile for API request volume.

#### Route53
- **Resource Types:** `aws_route53_zone`, `aws_route53_record`
- **How It Works:** Estimates cost based on hosted zone and record types.

#### Global Accelerator
- **Resource Type:** `aws_globalaccelerator_accelerator`
- **Usage Cost Keys:** `data_transfer_gb`
- **How It Works:** Base cost plus data transfer costs.

### Analytics & Big Data

#### EMR
- **Resource Type:** `aws_emr_cluster`
- **Required Attributes:** `instance_type`, `instance_count`, `release_label`
- **How It Works:** Estimates cost based on cluster instance types and count.

#### Glue
- **Resource Types:** `aws_glue_job`, `aws_glue_crawler`
- **Usage Cost Keys:** `dpu_hours`
- **How It Works:** Requires usage profile for DPU hours.

#### Athena
- **Resource Types:** `aws_athena_database`, `aws_athena_workgroup`
- **Usage Cost Keys:** `data_scanned_gb`
- **How It Works:** Requires usage profile for data scanned volume.

#### QuickSight
- **Resource Type:** `aws_quicksight_data_source`
- **Required Attributes:** Edition type
- **How It Works:** Estimates cost based on QuickSight edition.

### Monitoring & Logging

#### CloudWatch Logs
- **Resource Types:** `aws_cloudwatch_log_group`, `aws_cloudwatch_log_stream`
- **Usage Cost Keys:** `ingestion_gb`, `storage_gb`
- **How It Works:** Requires usage profile for log ingestion and storage.

#### CloudWatch Alarms
- **Resource Type:** `aws_cloudwatch_metric_alarm`
- **How It Works:** Base cost for alarm (typically free for standard metrics).

#### CloudWatch Insights
- **Resource Type:** `aws_cloudwatch_query_definition`
- **Usage Cost Keys:** `queries_scanned_gb`
- **How It Works:** Requires usage profile for data scanned.

### Security & Identity

#### Secrets Manager
- **Resource Type:** `aws_secretsmanager_secret`
- **Usage Cost Keys:** `api_requests`
- **How It Works:** Base storage cost plus API request costs.

#### KMS
- **Resource Types:** `aws_kms_key`, `aws_kms_alias`
- **Usage Cost Keys:** `api_requests`
- **How It Works:** Base cost for key storage plus API request costs.

#### WAF
- **Resource Types:** `aws_waf_web_acl`, `aws_wafv2_web_acl`
- **Usage Cost Keys:** `requests`
- **How It Works:** Requires usage profile for request volume.

#### Shield
- **Resource Type:** `aws_shield_protection`
- **How It Works:** Estimates cost based on Shield tier (Advanced vs Standard).

### AI/ML Services

#### SageMaker
- **Resource Types:** `aws_sagemaker_endpoint`, `aws_sagemaker_training_job`
- **Required Attributes:** Instance type, instance count
- **Usage Cost Keys:** `inference_hours`, `training_hours`
- **How It Works:** Estimates cost based on instance types and usage hours.

#### Comprehend
- **Resource Type:** `aws_comprehend_document_classifier`
- **Usage Cost Keys:** `characters_processed`
- **How It Works:** Requires usage profile for character processing volume.

#### Rekognition
- **Resource Type:** `aws_rekognition_collection`
- **Usage Cost Keys:** `images_processed`
- **How It Works:** Requires usage profile for image processing volume.

#### Transcribe
- **Resource Type:** `aws_transcribe_language_model`
- **Usage Cost Keys:** `audio_minutes`
- **How It Works:** Requires usage profile for audio transcription minutes.

#### Polly
- **Resource Type:** `aws_polly_lexicon`
- **Usage Cost Keys:** `characters_synthesized`
- **How It Works:** Requires usage profile for character synthesis volume.

### Developer Tools

#### CodeBuild
- **Resource Type:** `aws_codebuild_project`
- **Usage Cost Keys:** `build_minutes`
- **How It Works:** Requires usage profile for build minutes.

#### CodePipeline
- **Resource Type:** `aws_codepipeline`
- **Usage Cost Keys:** `pipeline_executions`
- **How It Works:** Requires usage profile for pipeline execution count.

#### CodeCommit
- **Resource Type:** `aws_codecommit_repository`
- **Usage Cost Keys:** `active_users`
- **How It Works:** Base cost plus active user costs.

#### Amplify
- **Resource Type:** `aws_amplify_app`
- **Usage Cost Keys:** `build_minutes`, `hosting_gb`
- **How It Works:** Requires usage profile for build and hosting costs.

### Other Services

#### WorkSpaces
- **Resource Type:** `aws_workspaces_workspace`
- **Required Attributes:** `bundle_id`
- **How It Works:** Estimates cost based on WorkSpaces bundle.

#### AppStream
- **Resource Type:** `aws_appstream_fleet`
- **Required Attributes:** `instance_type`, `fleet_type`
- **How It Works:** Estimates cost based on fleet instance type.

#### Backup
- **Resource Types:** `aws_backup_plan`, `aws_backup_vault`
- **Usage Cost Keys:** `backup_storage_gb`
- **How It Works:** Requires usage profile for backup storage volume.

### Free Resources

The following AWS resources are tracked but have no cost (for completeness):
- VPC, Subnets, Internet Gateway, Route Tables, Routes, Network ACLs
- Security Groups, Security Group Rules, Network Interfaces, Key Pairs
- IAM Roles, Policies, Users, Groups, Instance Profiles
- Resource Groups, CloudWatch Dashboards, Launch Configurations, Launch Templates
- Autoscaling Groups, Placement Groups

## Azure Handlers

### Compute Services

#### Virtual Machines
- **Resource Types:** `azurerm_virtual_machine`, `azurerm_linux_virtual_machine`, `azurerm_windows_virtual_machine`
- **Required Attributes:** `vm_size`, `location`
- **How It Works:** Extracts VM size and location, looks up Azure VM pricing. Supports both Linux and Windows VMs.

#### Virtual Machine Scale Sets
- **Resource Type:** `azurerm_virtual_machine_scale_set`
- **Required Attributes:** `vm_size`, `location`, `instances`
- **How It Works:** Estimates cost based on VM size and instance count.

#### Container Instances
- **Resource Type:** `azurerm_container_group`
- **Required Attributes:** Container configuration with CPU/memory
- **How It Works:** Calculates cost based on container CPU and memory allocation.

#### Batch
- **Resource Types:** `azurerm_batch_account`, `azurerm_batch_pool`
- **Required Attributes:** Pool VM size and node count
- **How It Works:** Estimates cost based on batch pool configuration.

### Storage Services

#### Storage Accounts
- **Resource Type:** `azurerm_storage_account`
- **Required Attributes:** `account_tier`, `account_replication_type`, `location`
- **Usage Cost Keys:** `storage_gb`, `transactions`
- **How It Works:** Base cost for storage account tier, plus usage-based costs for storage and transactions.

#### Storage Containers/Blobs
- **Resource Types:** `azurerm_storage_container`, `azurerm_storage_blob`
- **Usage Cost Keys:** `storage_gb`, `read_operations`, `write_operations`
- **How It Works:** Requires usage profile for storage and operation volumes.

#### Storage Tables
- **Resource Type:** `azurerm_storage_table`
- **Usage Cost Keys:** `storage_gb`, `transactions`
- **How It Works:** Requires usage profile for storage and transaction volumes.

#### Storage Queues
- **Resource Type:** `azurerm_storage_queue`
- **Usage Cost Keys:** `storage_gb`, `messages`
- **How It Works:** Requires usage profile for storage and message volumes.

#### Storage Shares (File)
- **Resource Type:** `azurerm_storage_share`
- **Usage Cost Keys:** `storage_gb`
- **How It Works:** Requires usage profile for storage volume.

#### Managed Disks
- **Resource Type:** `azurerm_managed_disk`
- **Required Attributes:** `storage_account_type`, `disk_size_gb`, `location`
- **How It Works:** Calculates cost based on disk type and size.

#### Snapshots
- **Resource Type:** `azurerm_snapshot`
- **Required Attributes:** Source disk size
- **How It Works:** Estimates snapshot storage cost.

### Container Services

#### AKS
- **Resource Types:** `azurerm_kubernetes_cluster`, `azurerm_kubernetes_cluster_node_pool`
- **Required Attributes:** Node pool VM size and node count
- **How It Works:** Estimates cost for control plane and node pools.

#### Container Registry
- **Resource Type:** `azurerm_container_registry`
- **Required Attributes:** `sku`, `location`
- **Usage Cost Keys:** `storage_gb`
- **How It Works:** Base cost for registry SKU, plus storage costs.

#### Service Fabric
- **Resource Type:** `azurerm_service_fabric_cluster`
- **Required Attributes:** Node type VM sizes and counts
- **How It Works:** Estimates cost based on cluster node configuration.

### App Services

#### App Service Plans
- **Resource Type:** `azurerm_app_service_plan`
- **Required Attributes:** `sku`, `location`
- **How It Works:** Estimates cost based on App Service plan SKU tier.

#### App Services
- **Resource Types:** `azurerm_app_service`, `azurerm_linux_web_app`, `azurerm_windows_web_app`
- **Required Attributes:** Associated App Service Plan
- **How It Works:** Cost is included in App Service Plan.

#### Function Apps
- **Resource Type:** `azurerm_function_app`
- **Required Attributes:** Consumption plan or App Service Plan
- **Usage Cost Keys:** `executions`, `execution_time_gb_seconds`
- **How It Works:** For consumption plans, requires usage profile for execution costs.

#### Logic Apps
- **Resource Type:** `azurerm_logic_app_workflow`
- **Usage Cost Keys:** `executions`, `actions`
- **How It Works:** Requires usage profile for execution and action counts.

#### Spring Cloud
- **Resource Type:** `azurerm_spring_cloud_service`
- **Required Attributes:** Service tier
- **How It Works:** Estimates cost based on Spring Cloud service tier.

### Messaging & Integration

#### Event Grid
- **Resource Types:** `azurerm_eventgrid_topic`, `azurerm_eventgrid_event_subscription`
- **Usage Cost Keys:** `operations`
- **How It Works:** Base cost plus operation costs via usage profile.

#### Event Hubs
- **Resource Types:** `azurerm_eventhub_namespace`, `azurerm_eventhub`
- **Required Attributes:** `sku`, `capacity`
- **Usage Cost Keys:** `ingress_gb`, `egress_gb`
- **How It Works:** Base cost for namespace SKU, plus throughput costs.

#### Service Bus
- **Resource Types:** `azurerm_servicebus_namespace`, `azurerm_servicebus_queue`, `azurerm_servicebus_topic`, `azurerm_servicebus_subscription`
- **Required Attributes:** Namespace SKU
- **Usage Cost Keys:** `operations`
- **How It Works:** Base cost for namespace, plus operation costs.

### Database Services

#### SQL Database
- **Resource Types:** `azurerm_mssql_database`, `azurerm_sql_database`
- **Required Attributes:** `service_tier`, `location`
- **How It Works:** Estimates cost based on SQL database service tier.

#### Cosmos DB
- **Resource Types:** `azurerm_cosmosdb_account`, `azurerm_cosmosdb_sql_database`, `azurerm_cosmosdb_sql_container`
- **Required Attributes:** `offer_type`, `consistency_policy`
- **Usage Cost Keys:** `request_units`, `storage_gb`
- **How It Works:** Base cost for account, plus RU and storage costs via usage profile.

#### PostgreSQL
- **Resource Types:** `azurerm_postgresql_server`, `azurerm_postgresql_database`
- **Required Attributes:** `sku_name`, `storage_mb`
- **How It Works:** Estimates cost based on PostgreSQL SKU and storage.

#### MySQL
- **Resource Types:** `azurerm_mysql_server`, `azurerm_mysql_database`
- **Required Attributes:** `sku_name`, `storage_mb`
- **How It Works:** Estimates cost based on MySQL SKU and storage.

#### MariaDB
- **Resource Type:** `azurerm_mariadb_server`
- **Required Attributes:** `sku_name`, `storage_mb`
- **How It Works:** Estimates cost based on MariaDB SKU and storage.

#### Redis Cache
- **Resource Type:** `azurerm_redis_cache`
- **Required Attributes:** `sku_name`, `capacity`
- **How It Works:** Estimates cost based on Redis cache SKU and capacity.

### Networking

#### Public IPs
- **Resource Type:** `azurerm_public_ip`
- **Required Attributes:** `sku`, `allocation_method`
- **How It Works:** Estimates cost based on IP SKU (Basic/Standard).

#### Load Balancers
- **Resource Type:** `azurerm_lb`
- **Required Attributes:** `sku`
- **Usage Cost Keys:** `data_processed_gb`
- **How It Works:** Base cost for load balancer SKU, plus data processing costs.

#### Application Gateway
- **Resource Type:** `azurerm_application_gateway`
- **Required Attributes:** `sku`, `sku_capacity`
- **Usage Cost Keys:** `data_processed_gb`
- **How It Works:** Base cost for gateway SKU, plus data processing costs.

#### Front Door
- **Resource Type:** `azurerm_frontdoor`
- **Usage Cost Keys:** `requests`, `data_transfer_gb`
- **How It Works:** Requires usage profile for request and data transfer volumes.

#### CDN
- **Resource Types:** `azurerm_cdn_profile`, `azurerm_cdn_endpoint`
- **Usage Cost Keys:** `data_transfer_gb`
- **How It Works:** Requires usage profile for data transfer volume.

#### Traffic Manager
- **Resource Type:** `azurerm_traffic_manager_profile`
- **Usage Cost Keys:** `queries`
- **How It Works:** Requires usage profile for DNS query volume.

#### VPN Gateway
- **Resource Types:** `azurerm_virtual_network_gateway`, `azurerm_vpn_gateway`
- **Required Attributes:** `sku`
- **Usage Cost Keys:** `data_transfer_gb`
- **How It Works:** Base cost for gateway SKU, plus data transfer costs.

#### ExpressRoute
- **Resource Type:** `azurerm_express_route_circuit`
- **Required Attributes:** `sku`, `bandwidth_in_mbps`
- **How It Works:** Estimates cost based on ExpressRoute SKU and bandwidth.

#### NAT Gateway
- **Resource Type:** `azurerm_nat_gateway`
- **Usage Cost Keys:** `data_processed_gb`
- **How It Works:** Base hourly cost plus data processing costs via usage profile.

### Analytics & Big Data

#### Data Factory
- **Resource Type:** `azurerm_data_factory`
- **Usage Cost Keys:** `activity_runs`, `data_movement_gb`
- **How It Works:** Requires usage profile for activity runs and data movement.

#### Databricks
- **Resource Type:** `azurerm_databricks_workspace`
- **Required Attributes:** Workspace SKU
- **Usage Cost Keys:** `dbu_hours`
- **How It Works:** Base cost for workspace, plus DBU hours via usage profile.

#### Synapse
- **Resource Type:** `azurerm_synapse_workspace`
- **Required Attributes:** Workspace configuration
- **Usage Cost Keys:** `sql_pool_hours`, `data_processed_gb`
- **How It Works:** Requires usage profile for SQL pool and data processing costs.

#### HDInsight
- **Resource Type:** `azurerm_hdinsight_cluster`
- **Required Attributes:** Cluster type, VM sizes, node counts
- **How It Works:** Estimates cost based on cluster VM configuration.

#### Stream Analytics
- **Resource Type:** `azurerm_stream_analytics_job`
- **Required Attributes:** Streaming units
- **Usage Cost Keys:** `streaming_units_hours`
- **How It Works:** Estimates cost based on streaming units.

### Monitoring & Logging

#### Log Analytics
- **Resource Type:** `azurerm_log_analytics_workspace`
- **Usage Cost Keys:** `data_ingested_gb`, `data_retention_gb`
- **How It Works:** Requires usage profile for data ingestion and retention.

#### Application Insights
- **Resource Type:** `azurerm_application_insights`
- **Usage Cost Keys:** `data_ingested_gb`
- **How It Works:** Requires usage profile for telemetry data ingestion.

#### Monitor Action Groups
- **Resource Type:** `azurerm_monitor_action_group`
- **How It Works:** Base cost (typically free).

#### Monitor Metric Alerts
- **Resource Type:** `azurerm_monitor_metric_alert`
- **How It Works:** Base cost (typically free).

### Security & Identity

#### Key Vault
- **Resource Types:** `azurerm_key_vault`, `azurerm_key_vault_secret`, `azurerm_key_vault_certificate`
- **Usage Cost Keys:** `operations`
- **How It Works:** Base cost for Key Vault, plus operation costs.

#### Role Assignments
- **Resource Types:** `azurerm_role_assignment`, `azurerm_role_definition`
- **How It Works:** Free resource (IAM).

#### User Assigned Identity
- **Resource Type:** `azurerm_user_assigned_identity`
- **How It Works:** Free resource.

### AI/ML Services

#### Cognitive Services
- **Resource Type:** `azurerm_cognitive_account`
- **Required Attributes:** `kind`, `sku_name`
- **Usage Cost Keys:** `transactions`
- **How It Works:** Base cost for cognitive service SKU, plus transaction costs.

#### Machine Learning
- **Resource Type:** `azurerm_machine_learning_workspace`
- **Required Attributes:** Workspace SKU
- **Usage Cost Keys:** `compute_hours`
- **How It Works:** Base cost for workspace, plus compute hours via usage profile.

#### Search
- **Resource Type:** `azurerm_search_service`
- **Required Attributes:** `sku`, `replica_count`, `partition_count`
- **How It Works:** Estimates cost based on Search service SKU and scale.

### Free Resources

The following Azure resources are tracked but have no cost:
- Virtual Networks, Subnets, Network Security Groups, Network Security Rules
- Network Interfaces, Route Tables, Routes, Network Watcher
- Resource Groups, Management Locks, Availability Sets, Proximity Placement Groups

## GCP Handlers

### Compute Services

#### Compute Engine
- **Resource Type:** `google_compute_instance`
- **Required Attributes:** `machine_type`, `zone` or `region`
- **How It Works:** Extracts machine type and zone/region, looks up GCP Compute Engine pricing. Automatically converts zones to regions.

#### Compute Templates
- **Resource Type:** `google_compute_instance_template`
- **Required Attributes:** Template with machine type
- **How It Works:** Estimates cost based on template machine type.

#### Instance Groups
- **Resource Type:** `google_compute_instance_group`
- **Required Attributes:** Associated instance template
- **How It Works:** Estimates cost based on group size and instance template.

#### Autoscalers
- **Resource Type:** `google_compute_autoscaler`
- **Required Attributes:** Target instance group
- **How It Works:** Cost is included in instance group estimates.

#### Compute Disks
- **Resource Type:** `google_compute_disk`
- **Required Attributes:** `type`, `size`, `zone`
- **How It Works:** Calculates cost based on disk type and size.

#### Compute Snapshots
- **Resource Type:** `google_compute_snapshot`
- **Required Attributes:** Source disk size
- **How It Works:** Estimates snapshot storage cost.

### Storage Services

#### Cloud Storage
- **Resource Types:** `google_storage_bucket`, `google_storage_bucket_object`
- **Required Attributes:** `location`
- **Usage Cost Keys:** `storage_gb`, `class_a_operations`, `class_b_operations`, `data_transfer_gb`
- **How It Works:** Requires usage profile for storage, operations, and data transfer volumes.

### Container Services

#### GKE
- **Resource Types:** `google_container_cluster`, `google_container_node_pool`
- **Required Attributes:** Node pool machine type and node count
- **How It Works:** Estimates cost for control plane and node pools.

#### Cloud Run
- **Resource Type:** `google_cloud_run_service`
- **Required Attributes:** Container configuration
- **Usage Cost Keys:** `requests`, `cpu_seconds`, `memory_gb_seconds`
- **How It Works:** Requires usage profile for request, CPU, and memory usage.

#### Artifact Registry
- **Resource Type:** `google_artifact_registry_repository`
- **Usage Cost Keys:** `storage_gb`
- **How It Works:** Requires usage profile for storage volume.

### Serverless Services

#### Cloud Functions
- **Resource Types:** `google_cloudfunctions_function`, `google_cloudfunctions2_function`
- **Required Attributes:** Function configuration
- **Usage Cost Keys:** `invocations`, `cpu_seconds`, `memory_gb_seconds`
- **How It Works:** Requires usage profile for invocation, CPU, and memory usage.

#### Cloud Scheduler
- **Resource Type:** `google_cloud_scheduler_job`
- **Usage Cost Keys:** `job_executions`
- **How It Works:** Requires usage profile for job execution count.

#### Pub/Sub
- **Resource Types:** `google_pubsub_topic`, `google_pubsub_subscription`
- **Usage Cost Keys:** `messages`, `data_ingested_gb`
- **How It Works:** Requires usage profile for message and data volumes.

#### Cloud Tasks
- **Resource Type:** `google_cloud_tasks_queue`
- **Usage Cost Keys:** `task_executions`
- **How It Works:** Requires usage profile for task execution count.

#### Cloud Endpoints
- **Resource Type:** `google_endpoints_service`
- **Usage Cost Keys:** `requests`
- **How It Works:** Requires usage profile for API request volume.

### Database Services

#### Cloud SQL
- **Resource Type:** `google_sql_database_instance`
- **Required Attributes:** `database_version`, `settings.tier`, `settings.disk_size`
- **How It Works:** Estimates cost based on SQL instance tier and storage.

#### SQL Database
- **Resource Type:** `google_sql_database`
- **How It Works:** Cost is included in Cloud SQL instance.

#### Spanner
- **Resource Types:** `google_spanner_instance`, `google_spanner_database`
- **Required Attributes:** `config`, `num_nodes`
- **Usage Cost Keys:** `storage_gb`, `operations`
- **How It Works:** Base cost for nodes, plus storage and operation costs.

#### Firestore
- **Resource Type:** `google_firestore_index`
- **Usage Cost Keys:** `storage_gb`, `reads`, `writes`, `deletes`
- **How It Works:** Requires usage profile for storage and operation volumes.

#### Datastore
- **Resource Type:** `google_datastore_index`
- **Usage Cost Keys:** `storage_gb`, `entity_reads`, `entity_writes`
- **How It Works:** Requires usage profile for storage and entity operations.

#### Bigtable
- **Resource Types:** `google_bigtable_instance`, `google_bigtable_table`, `google_bigtable_cluster`
- **Required Attributes:** Cluster configuration
- **Usage Cost Keys:** `storage_gb`, `operations`
- **How It Works:** Base cost for cluster nodes, plus storage and operation costs.

#### Redis
- **Resource Type:** `google_redis_instance`
- **Required Attributes:** `tier`, `memory_size_gb`
- **How It Works:** Estimates cost based on Redis tier and memory size.

### Analytics & Big Data

#### BigQuery
- **Resource Types:** `google_bigquery_dataset`, `google_bigquery_table`, `google_bigquery_job`, `google_bigquery_iam_binding`
- **Usage Cost Keys:** `data_scanned_gb`, `storage_gb`
- **How It Works:** Requires usage profile for data scanned and storage volumes.

#### Dataflow
- **Resource Type:** `google_dataflow_job`
- **Required Attributes:** Job configuration
- **Usage Cost Keys:** `vcpu_hours`, `memory_gb_hours`
- **How It Works:** Requires usage profile for vCPU and memory hours.

#### Dataproc
- **Resource Types:** `google_dataproc_cluster`, `google_dataproc_job`
- **Required Attributes:** Cluster machine types and node counts
- **Usage Cost Keys:** `cluster_hours`
- **How It Works:** Base cost for cluster nodes, plus usage hours.

### Networking

#### Compute Addresses
- **Resource Type:** `google_compute_address`
- **Required Attributes:** `address_type`
- **How It Works:** Estimates cost based on address type (static vs ephemeral).

#### Load Balancing
- **Resource Types:** `google_compute_backend_bucket`, `google_compute_backend_service`, `google_compute_url_map`, `google_compute_https_proxy`, `google_compute_global_forwarding_rule`, `google_compute_forwarding_rule`
- **Usage Cost Keys:** `data_processed_gb`
- **How It Works:** Base cost for load balancer, plus data processing costs.

#### Cloud DNS
- **Resource Types:** `google_dns_managed_zone`, `google_dns_record_set`
- **Usage Cost Keys:** `queries`
- **How It Works:** Requires usage profile for DNS query volume.

#### Cloud VPN
- **Resource Type:** `google_compute_vpn_tunnel`
- **Usage Cost Keys:** `data_transfer_gb`
- **How It Works:** Base cost plus data transfer costs via usage profile.

#### Cloud Router
- **Resource Types:** `google_compute_router`, `google_compute_router_interface`, `google_compute_router_peer`, `google_compute_router_nat`
- **Usage Cost Keys:** `data_processed_gb`
- **How It Works:** Base cost for router, plus NAT data processing costs.

### Monitoring & Logging

#### Logging
- **Resource Types:** `google_logging_project_sink`, `google_logging_metric`
- **Usage Cost Keys:** `log_ingestion_gb`, `log_storage_gb`
- **How It Works:** Requires usage profile for log ingestion and storage.

#### Monitoring
- **Resource Types:** `google_monitoring_alert_policy`, `google_monitoring_notification_channel`, `google_monitoring_uptime_check_config`
- **How It Works:** Base cost (typically free for standard metrics).

### AI/ML Services

#### Vertex AI
- **Resource Types:** `google_vertex_ai_endpoint`, `google_vertex_ai_model`
- **Required Attributes:** Model configuration
- **Usage Cost Keys:** `prediction_requests`, `training_hours`
- **How It Works:** Requires usage profile for prediction requests and training hours.

#### ML Engine
- **Resource Type:** `google_ml_engine_model`
- **Usage Cost Keys:** `prediction_requests`, `training_hours`
- **How It Works:** Requires usage profile for prediction and training costs.

### Developer Tools

#### Cloud Build
- **Resource Types:** `google_cloudbuild_trigger`, `google_cloudbuild_worker_pool`
- **Usage Cost Keys:** `build_minutes`
- **How It Works:** Requires usage profile for build minutes.

### Other Services

#### Cloud IoT
- **Resource Type:** `google_cloudiot_device_registry`
- **Usage Cost Keys:** `device_messages`
- **How It Works:** Requires usage profile for device message volume.

#### Composer
- **Resource Type:** `google_composer_environment`
- **Required Attributes:** Environment configuration
- **Usage Cost Keys:** `environment_hours`
- **How It Works:** Base cost for environment, plus usage hours.

#### Apigee
- **Resource Types:** `google_apigee_organization`, `google_apigee_environment`
- **Required Attributes:** Organization tier
- **Usage Cost Keys:** `api_requests`
- **How It Works:** Base cost for Apigee tier, plus API request costs.

### Free Resources

The following GCP resources are tracked but have no cost:
- Compute Networks, Subnetworks, Firewalls, Routes
- Router Interfaces, Router Peers
- IAM Bindings, IAM Members, IAM Policies (Project, Folder, Organization, Service Account)
- Projects, Folders, Organizations, Project Metadata
- Health Checks, Backend Buckets

## Handler Requirements

### Common Requirements

Most handlers require:

1. **Region/Location Information:** Handlers automatically extract region from:
   - Resource attributes (`region`, `location`, `zone`, `availability_zone`)
   - Provider configuration
   - Defaults to provider-specific default region if not found

2. **Resource-Specific Attributes:** Each handler requires specific attributes (e.g., `instance_type`, `vm_size`, `machine_type`)

3. **Pricing Data:** Handlers look up pricing from:
   - Local SQLite cache (if synced)
   - Cloud provider APIs (if online and credentials available)
   - Bundled pricing snapshots (fallback)

### Missing Attributes

If required attributes are missing, handlers return:
- **Cost:** $0.00
- **Confidence:** `unknown`
- **Details:** Error message indicating missing attribute

### Pricing Lookup Failures

If pricing cannot be found, handlers return:
- **Cost:** $0.00
- **Confidence:** `unknown`
- **Details:** Message indicating pricing not found

## Usage-Based Cost Modeling

Many handlers support usage-based cost modeling for variable costs. These handlers require usage profiles to provide accurate estimates.

### Usage Profile Options

1. **Preset Profiles:** Use `--usage-profile low|medium|high`
2. **Custom Profiles:** Use `--usage-file path/to/profile.yaml`

### Handlers Requiring Usage Profiles

The following handlers require usage profiles for accurate cost estimation:

**AWS:**
- S3 (storage, requests, data transfer)
- Lambda (invocations, duration)
- Step Functions (state transitions)
- SNS/SQS (notifications/requests)
- Kinesis (put records, data)
- CloudFront (data transfer, requests)
- NAT Gateway (data processed)
- API Gateway (requests)
- ECR (storage)
- ELB/ALB/NLB (LCUs)
- Glue (DPU hours)
- Athena (data scanned)
- CloudWatch Logs (ingestion, storage)
- Secrets Manager/KMS (API requests)
- WAF (requests)
- SageMaker (inference/training hours)
- AI/ML services (processing volumes)

**Azure:**
- Storage Accounts (storage, transactions)
- Function Apps (executions, execution time)
- Logic Apps (executions, actions)
- Event Grid/Hubs/Service Bus (operations, throughput)
- Cosmos DB (request units, storage)
- Data Factory (activity runs, data movement)
- Databricks (DBU hours)
- Synapse (SQL pool hours, data processed)
- Log Analytics (data ingested)
- Application Insights (data ingested)
- Key Vault (operations)
- Cognitive Services (transactions)

**GCP:**
- Cloud Storage (storage, operations, data transfer)
- Cloud Run (requests, CPU, memory)
- Cloud Functions (invocations, CPU, memory)
- Pub/Sub (messages, data)
- Cloud Tasks (task executions)
- Cloud Endpoints (requests)
- Spanner (storage, operations)
- Firestore (storage, reads, writes, deletes)
- Datastore (storage, entity operations)
- Bigtable (storage, operations)
- BigQuery (data scanned, storage)
- Dataflow (vCPU hours, memory hours)
- Dataproc (cluster hours)
- Load Balancing (data processed)
- Cloud DNS (queries)
- Cloud VPN (data transfer)
- Cloud Router NAT (data processed)
- Logging (log ingestion, storage)
- Vertex AI (prediction requests, training hours)
- Cloud Build (build minutes)
- Cloud IoT (device messages)
- Composer (environment hours)
- Apigee (API requests)

### Creating Usage Profiles

See the [Usage-Based Cost Modeling Guide](../reference/usage-profiles.md) for details on creating custom usage profiles.

## Best Practices

1. **Always specify regions** in your Terraform configurations for accurate pricing
2. **Use usage profiles** for services with variable costs (storage, requests, data transfer)
3. **Sync pricing data** regularly with `terraquote pricing sync` for up-to-date estimates
4. **Review confidence levels** in estimates - `unknown` confidence indicates missing data
5. **Check handler details** for specific attribute requirements

## Troubleshooting

### Handler Returns $0.00 with Unknown Confidence

**Possible Causes:**
- Missing required attributes in Terraform configuration
- Pricing data not available in cache or API
- Region not specified or invalid

**Solutions:**
- Verify required attributes are set in Terraform
- Run `terraquote pricing sync --providers <provider>` to update pricing cache
- Check region/location values are correct

### Usage-Based Costs Not Calculated

**Possible Causes:**
- Handler requires usage profile but none provided
- Usage profile missing required keys

**Solutions:**
- Use `--usage-profile` or `--usage-file` flags
- Verify usage profile includes all required keys for the handler
- Check handler documentation for required usage cost keys

### Pricing Lookup Errors

**Possible Causes:**
- Network connectivity issues
- Invalid cloud provider credentials
- Pricing API rate limits

**Solutions:**
- Use `--offline` flag to use cached pricing only
- Verify credentials are configured correctly
- Wait and retry if hitting rate limits
