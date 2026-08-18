package components

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdklabs/cdk-proserve-lib-go/cdklabscdkproservelib/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdklabs/cdk-proserve-lib-go/cdklabscdkproservelib/components/internal"
)

// Manages an AWS Identity and Access Management Server Certificate for use in regions/partitions where AWS Certificate Manager is not available.
//
// This construct allows you to create an IAM Server Certificate using a certificate and private key stored in either
// AWS Systems Manager Parameter Store or AWS Secrets Manager. It uses a Custom Resource to manage the lifecycle of the
// server certificate.
//
// The construct also handles encryption for the framework resources using either a provided KMS key or an
// AWS managed key.
//
// Example:
//   import { Key } from 'aws-cdk-lib/aws-kms';
//   import { Secret } from 'aws-cdk-lib/aws-secretsmanager';
//   import { StringParameter } from 'aws-cdk-lib/aws-ssm';
//   import { IamServerCertificate } from '@cdklabs/cdk-proserve-lib/constructs';
//
//   const keyArn = 'arn:aws:kms:us-east-1:111111111111:key/sample-key-id';
//   const key = Key.fromKeyArn(this, 'Encryption', keyArn);
//
//   const certificateData = StringParameter.fromSecureStringParameterAttributes(this, 'CertificateData', {
//        parameterName: 'sample-parameter',
//        encryptionKey: key
//   });
//
//   const privateKeyData = Secret.fromSecretAttributes(this, 'PrivateKeySecret', {
//        encryptionKey: key,
//        secretCompleteArn: 'arn:aws:secretsmanager:us-east-1:111111111111:secret:PrivateKeySecret-aBc123'
//   });
//
//   const certificate = new IamServerCertificate(this, 'ServerCertificate', {
//        certificate: {
//            parameter: certificateData,
//            encryption: key
//        },
//        privateKey: {
//            secret: privateKeyData,
//            encryption: key
//        },
//        prefix: 'myapp'
//   });
//
// Experimental.
type IamServerCertificate interface {
	constructs.Construct
	// ARN for the created AWS IAM Server Certificate.
	// Experimental.
	Arn() *string
	// The tree node.
	// Experimental.
	Node() constructs.Node
	// Returns a string representation of this construct.
	// Experimental.
	ToString() *string
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	// Experimental.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for IamServerCertificate
type jsiiProxy_IamServerCertificate struct {
	internal.Type__constructsConstruct
}

func (j *jsiiProxy_IamServerCertificate) Arn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"arn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IamServerCertificate) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}


// Creates a new AWS IAM Server Certificate.
// Experimental.
func NewIamServerCertificate(scope constructs.Construct, id *string, props *IamServerCertificateProps) IamServerCertificate {
	_init_.Initialize()

	if err := validateNewIamServerCertificateParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_IamServerCertificate{}

	_jsii_.Create(
		"@cdklabs/cdk-proserve-lib.constructs.IamServerCertificate",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Creates a new AWS IAM Server Certificate.
// Experimental.
func NewIamServerCertificate_Override(i IamServerCertificate, scope constructs.Construct, id *string, props *IamServerCertificateProps) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdklabs/cdk-proserve-lib.constructs.IamServerCertificate",
		[]interface{}{scope, id, props},
		i,
	)
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
// Experimental.
func IamServerCertificate_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateIamServerCertificate_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdklabs/cdk-proserve-lib.constructs.IamServerCertificate",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IamServerCertificate) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		i,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IamServerCertificate) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		i,
		"with",
		args,
		&returns,
	)

	return returns
}

