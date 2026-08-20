package components

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awss3"
)

// Properties for ServerAccessLogsBucket construct.
//
// Creates a secure S3 bucket configured to receive server access logs from other S3 buckets.
// The bucket is configured with encryption, versioning, and appropriate bucket policies.
// Experimental.
type ServerAccessLogsBucketProps struct {
	// Automatically delete objects when the bucket is removed.
	//
	// Only applies when removalPolicy is DESTROY.
	// When enabled, all objects in the bucket will be deleted before the bucket is destroyed.
	// Default: false.
	//
	// Experimental.
	AutoDeleteObjects *bool `field:"optional" json:"autoDeleteObjects" yaml:"autoDeleteObjects"`
	// Optional bucket name. If not provided, CloudFormation will generate a unique name.
	//
	// Must follow S3 bucket naming rules (lowercase, no underscores, globally unique).
	// Default: - CloudFormation generated name.
	//
	// Experimental.
	BucketName *string `field:"optional" json:"bucketName" yaml:"bucketName"`
	// Optional lifecycle rules for log retention management.
	//
	// Use lifecycle rules to automatically transition or expire old log files.
	// Common patterns include transitioning to cheaper storage classes or deleting logs after a retention period.
	// Default: - No lifecycle rules.
	//
	// Experimental.
	LifecycleRules *[]*awss3.LifecycleRule `field:"optional" json:"lifecycleRules" yaml:"lifecycleRules"`
	// Optional prefix path for log objects.
	//
	// Applied to the bucket policy resource ARN to restrict where logs can be written.
	// The construct enforces a single trailing forward slash (/), appending one
	// if absent, so the prefix always scopes to a folder.
	// Default: - No prefix (logs can be written to bucket root).
	//
	// Experimental.
	LogPrefix *string `field:"optional" json:"logPrefix" yaml:"logPrefix"`
	// Removal policy for the bucket.
	//
	// Controls what happens to the bucket when the CloudFormation stack is deleted.
	// - RETAIN: Bucket is retained (recommended for log data)
	// - DESTROY: Bucket is deleted (requires autoDeleteObjects=true if bucket contains objects)
	// - SNAPSHOT: Not applicable for S3 buckets.
	// Default: RemovalPolicy.RETAIN
	//
	// Experimental.
	RemovalPolicy awscdk.RemovalPolicy `field:"optional" json:"removalPolicy" yaml:"removalPolicy"`
	// Optional IAM role for replication.
	//
	// If not specified and replication rules are provided, a new role will be created automatically.
	// The role must have permissions to read from the source bucket and write to destination buckets.
	// Default: - Auto-generated role when replication rules are specified.
	//
	// Experimental.
	ReplicationRole awsiam.IRole `field:"optional" json:"replicationRole" yaml:"replicationRole"`
	// Optional replication rules for cross-region or cross-account replication.
	//
	// Replication requires versioning to be enabled on both source and destination buckets.
	// Leave `versioned` unset to accept the default of true; explicitly setting
	// it to false alongside these rules is an error rather than being silently
	// overridden, since enabling versioning changes behavior and incurs cost.
	// Default: - No replication rules.
	//
	// Experimental.
	ReplicationRules *[]*awss3.ReplicationRule `field:"optional" json:"replicationRules" yaml:"replicationRules"`
	// Source AWS account IDs that are allowed to deliver logs.
	//
	// Used to configure aws:SourceAccount condition in the bucket policy.
	// Default: - Current account only.
	//
	// Experimental.
	SourceAccountIds *[]*string `field:"optional" json:"sourceAccountIds" yaml:"sourceAccountIds"`
	// Source buckets that will deliver logs to this bucket.
	//
	// Used to configure aws:SourceArn condition in the bucket policy.
	// To reference a bucket this stack does not create, import it first with
	// `Bucket.fromBucketArn(...)` or `Bucket.fromBucketName(...)`.
	// Default: - Allows any bucket in the same account to deliver logs.
	//
	// Experimental.
	SourceBuckets *[]awss3.IBucket `field:"optional" json:"sourceBuckets" yaml:"sourceBuckets"`
	// Enable versioning on the bucket.
	//
	// Versioning helps maintain an audit trail and recover from accidental deletions.
	// Must not be set to false when `replicationRules` are provided, as
	// replication requires versioning; that combination produces an error.
	// Default: true.
	//
	// Experimental.
	Versioned *bool `field:"optional" json:"versioned" yaml:"versioned"`
}

