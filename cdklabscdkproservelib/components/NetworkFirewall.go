package components

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdklabs/cdk-proserve-lib-go/cdklabscdkproservelib/jsii"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsnetworkfirewall"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdklabs/cdk-proserve-lib-go/cdklabscdkproservelib/components/internal"
)

// Creates an AWS Network Firewall using a user-supplied Suricata rules file in a VPC.
//
// Follows guidelines that can be found at:.
//
// Example:
//   import { NetworkFirewall } from '@cdklabs/cdk-proserve-lib/constructs';
//
//   new NetworkFirewall(this, 'Firewall', {
//     vpc,
//     firewallSubnets: vpc.selectSubnets({subnetGroupName: 'firewall'}).subnets,
//     suricataRulesFilePath: './firewall-rules-suricata.txt',
//     suricataRulesCapacity: 1000  // perform your own calculation based on the rules
//   });
//
// See: https://aws.github.io/aws-security-services-best-practices/guides/network-firewall/
//
// Experimental.
type NetworkFirewall interface {
	constructs.Construct
	// The underlying CloudFormation Network Firewall resource.
	// Experimental.
	Firewall() awsnetworkfirewall.CfnFirewall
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

// The jsii proxy struct for NetworkFirewall
type jsiiProxy_NetworkFirewall struct {
	internal.Type__constructsConstruct
}

func (j *jsiiProxy_NetworkFirewall) Firewall() awsnetworkfirewall.CfnFirewall {
	var returns awsnetworkfirewall.CfnFirewall
	_jsii_.Get(
		j,
		"firewall",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetworkFirewall) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}


// Creates an AWS Network Firewall using a user-supplied Suricata rules file in a VPC.
// Experimental.
func NewNetworkFirewall(scope constructs.Construct, id *string, props *NetworkFirewallProps) NetworkFirewall {
	_init_.Initialize()

	if err := validateNewNetworkFirewallParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_NetworkFirewall{}

	_jsii_.Create(
		"@cdklabs/cdk-proserve-lib.constructs.NetworkFirewall",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Creates an AWS Network Firewall using a user-supplied Suricata rules file in a VPC.
// Experimental.
func NewNetworkFirewall_Override(n NetworkFirewall, scope constructs.Construct, id *string, props *NetworkFirewallProps) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdklabs/cdk-proserve-lib.constructs.NetworkFirewall",
		[]interface{}{scope, id, props},
		n,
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
func NetworkFirewall_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateNetworkFirewall_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdklabs/cdk-proserve-lib.constructs.NetworkFirewall",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetworkFirewall) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		n,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetworkFirewall) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		n,
		"with",
		args,
		&returns,
	)

	return returns
}

