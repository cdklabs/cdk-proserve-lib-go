package components

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdklabs/cdk-proserve-lib-go/cdklabscdkproservelib/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdklabs/cdk-proserve-lib-go/cdklabscdkproservelib/components/internal"
)

// Starts an EC2 Image Builder Pipeline and optionally waits for the build to complete.
//
// This construct is useful if you want to create an image as part of your IaC
// deployment. By waiting for completion of this construct, you can use the
// image in the same deployment by retrieving the AMI and passing it to an EC2
// build step.
//
// Example:
//   import { Duration } from 'aws-cdk-lib';
//   import { Topic } from 'aws-cdk-lib/aws-sns';
//   import { Ec2ImageBuilderStart } from '@cdklabs/cdk-proserve-lib/constructs';
//
//   const topic = Topic.fromTopicArn(
//     this,
//     'MyTopic',
//     'arn:aws:sns:us-east-1:123456789012:my-notification-topic'
//   );
//   new Ec2ImageBuilderStart(this, 'ImageBuilderStart', {
//     pipelineArn:
//       'arn:aws:imagebuilder:us-east-1:123456789012:image-pipeline/my-image-pipeline',
//     waitForCompletion: {
//       topic: topic,
//       timeout: Duration.hours(7)  // wait up to 7 hours for completion
//     }
//   });
//
// Experimental.
type Ec2ImageBuilderStart interface {
	constructs.Construct
	// The ARN of the image build version created by the pipeline execution.
	// Experimental.
	ImageBuildVersionArn() *string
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

// The jsii proxy struct for Ec2ImageBuilderStart
type jsiiProxy_Ec2ImageBuilderStart struct {
	internal.Type__constructsConstruct
}

func (j *jsiiProxy_Ec2ImageBuilderStart) ImageBuildVersionArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"imageBuildVersionArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Ec2ImageBuilderStart) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}


// Starts an EC2 Image Builder Pipeline and optionally waits for the build to complete.
// Experimental.
func NewEc2ImageBuilderStart(scope constructs.Construct, id *string, props *Ec2ImageBuilderStartProps) Ec2ImageBuilderStart {
	_init_.Initialize()

	if err := validateNewEc2ImageBuilderStartParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_Ec2ImageBuilderStart{}

	_jsii_.Create(
		"@cdklabs/cdk-proserve-lib.constructs.Ec2ImageBuilderStart",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Starts an EC2 Image Builder Pipeline and optionally waits for the build to complete.
// Experimental.
func NewEc2ImageBuilderStart_Override(e Ec2ImageBuilderStart, scope constructs.Construct, id *string, props *Ec2ImageBuilderStartProps) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdklabs/cdk-proserve-lib.constructs.Ec2ImageBuilderStart",
		[]interface{}{scope, id, props},
		e,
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
func Ec2ImageBuilderStart_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateEc2ImageBuilderStart_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdklabs/cdk-proserve-lib.constructs.Ec2ImageBuilderStart",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func (e *jsiiProxy_Ec2ImageBuilderStart) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		e,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (e *jsiiProxy_Ec2ImageBuilderStart) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		e,
		"with",
		args,
		&returns,
	)

	return returns
}

