package components

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdklabs/cdk-proserve-lib-go/cdklabscdkproservelib/jsii"

	"github.com/aws/aws-cdk-go/awscdk/v2/awss3"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdklabs/cdk-proserve-lib-go/cdklabscdkproservelib/components/internal"
)

// A secure S3 bucket configured to receive server access logs from other S3 buckets.
//
// The bucket policy includes conditions to restrict log delivery to specified
// source buckets and accounts, following AWS security best practices.
//
// Example:
//   import { ServerAccessLogsBucket } from '@cdklabs/cdk-proserve-lib/constructs';
//
//   const logsBucket = new ServerAccessLogsBucket(this, 'LogsBucket', {
//     bucketName: 'my-access-logs',
//     sourceBuckets: [sourceBucket1, sourceBucket2],
//     logPrefix: 'logs/',
//     versioned: true,
//   });
//
// Experimental.
type ServerAccessLogsBucket interface {
	constructs.Construct
	// The S3 bucket configured for receiving server access logs.
	// Experimental.
	Bucket() awss3.Bucket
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

// The jsii proxy struct for ServerAccessLogsBucket
type jsiiProxy_ServerAccessLogsBucket struct {
	internal.Type__constructsConstruct
}

func (j *jsiiProxy_ServerAccessLogsBucket) Bucket() awss3.Bucket {
	var returns awss3.Bucket
	_jsii_.Get(
		j,
		"bucket",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ServerAccessLogsBucket) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}


// Experimental.
func NewServerAccessLogsBucket(scope constructs.Construct, id *string, props *ServerAccessLogsBucketProps) ServerAccessLogsBucket {
	_init_.Initialize()

	if err := validateNewServerAccessLogsBucketParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_ServerAccessLogsBucket{}

	_jsii_.Create(
		"@cdklabs/cdk-proserve-lib.constructs.ServerAccessLogsBucket",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Experimental.
func NewServerAccessLogsBucket_Override(s ServerAccessLogsBucket, scope constructs.Construct, id *string, props *ServerAccessLogsBucketProps) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdklabs/cdk-proserve-lib.constructs.ServerAccessLogsBucket",
		[]interface{}{scope, id, props},
		s,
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
func ServerAccessLogsBucket_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateServerAccessLogsBucket_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdklabs/cdk-proserve-lib.constructs.ServerAccessLogsBucket",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_ServerAccessLogsBucket) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		s,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_ServerAccessLogsBucket) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		s,
		"with",
		args,
		&returns,
	)

	return returns
}

