package main

import (
	"context"
	"fmt"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/request"
	"github.com/crossplane/function-sdk-go/resource"
	"github.com/crossplane/function-sdk-go/resource/composed"
	"github.com/crossplane/function-sdk-go/response"
	"github.com/upbound/provider-aws/apis/namespaced/iam/v1beta1"
	iamv1beta1 "github.com/upbound/provider-aws/apis/namespaced/iam/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Function returns whatever response you ask it to.
type Function struct {
	fnv1.UnimplementedFunctionRunnerServiceServer

	log logging.Logger
}

// RunFunction runs the Function.
func (f *Function) RunFunction(_ context.Context, req *fnv1.RunFunctionRequest) (*fnv1.RunFunctionResponse, error) {
	f.log.Info("Running function", "tag", req.GetMeta().GetTag())

	rsp := response.To(req, response.DefaultTTL)

	in := &v1beta1.Input{}

	if err := request.GetInput(req, in); err != nil {
		response.ConditionFalse(rsp, "FunctionSuccess", "InternalError").
			WithMessage("Cannot get function input").
			TargetCompositeAndClaim()

		response.Fatal(rsp, errors.Wrapf(err, "cannot get Function input from %T", req))
		return rsp, nil
	}

	desired, err := request.GetDesiredComposedResources(req)
	if err != nil {
		response.Fatal(rsp, errors.Wrapf(err, "cannot get desired resources from %T", req))
		return rsp, nil
	}

	// Add the IAM scheme to the composed scheme
	if err := iamv1beta1.SchemeBuilder.AddToScheme(composed.Scheme); err != nil {
		response.Fatal(rsp, errors.Wrapf(err, "cannot add IAM scheme"))
		return rsp, nil
	}

	clusterRoleDescription := fmt.Sprintf("Role to be used by EKS Cluster %s", in.ObjectMeta.Name)

	// EKS cluster assume role policy - this is required for IAM roles
	assumeRolePolicy := `{
        "Version": "2012-10-17",
        "Statement": [
            {
                "Effect": "Allow",
                "Principal": {
                    "Service": "eks.amazonaws.com"
                },
                "Action": "sts:AssumeRole"
            }
        ]
    }`

	clusterRole := &iamv1beta1.Role{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-eks-cluster-role", in.ObjectMeta.Name),
			Namespace: in.ObjectMeta.Namespace,
		},
		Spec: iamv1beta1.RoleSpec{
			ForProvider: iamv1beta1.RoleParameters{
				Description:      &clusterRoleDescription,
				AssumeRolePolicy: &assumeRolePolicy,
			},
		},
	}

	cd, err := composed.From(clusterRole)
	if err != nil {
		response.Fatal(rsp, errors.Wrapf(err, "cannot convert %T to %T", clusterRole, &composed.Unstructured{}))
		return rsp, nil
	}

	resourceName := fmt.Sprintf("%s-eks-cluster-role", in.ObjectMeta.Name)
	desired[resource.Name(resourceName)] = &resource.DesiredComposed{
		Resource: cd,
	}

	if err := response.SetDesiredComposedResources(rsp, desired); err != nil {
		response.Fatal(rsp, errors.Wrapf(err, "cannot set desired composed resources in %T", rsp))
		return rsp, nil
	}

	response.ConditionTrue(rsp, "FunctionSuccess", "Success").
		TargetCompositeAndClaim()

	return rsp, nil
}
