package guard

import "testing"

// With a production profile, an aws command that only reads goes through; what writes,
// what hands out a secret and what the guard does not recognise still asks.
func TestAWSReadOnlyInProduction(t *testing.T) {
	p := Policy{ProductionAWSProfiles: []string{"prod"}}
	cases := []struct {
		cmd  string
		want Verdict
	}{
		// reads
		{"aws ecs describe-services --cluster c --services s --profile prod", Allow},
		{"aws logs tail /ecs/app --since 1h --profile prod", Allow},
		{"aws logs filter-log-events --log-group-name /x --filter-pattern ERROR --profile prod", Allow},
		{"aws logs get-log-events --log-group-name /x --log-stream-name y --profile prod", Allow},
		{"aws sts get-caller-identity --profile prod", Allow},
		{"aws s3 ls s3://bucket/ --profile prod", Allow},
		{"aws s3api list-objects-v2 --bucket b --profile prod", Allow},
		{"aws --profile prod --region eu-west-1 --output json ec2 describe-instances", Allow},
		{"aws --profile=prod --no-cli-pager cloudformation describe-stacks", Allow},
		{"AWS_PROFILE=prod aws cloudformation list-stacks", Allow},
		{"export AWS_PROFILE=prod; aws cloudformation list-stacks", Ask}, // the export itself asks, as before
		{"aws cloudformation get-template --stack-name s --profile prod", Allow},
		{"aws cloudformation validate-template --template-body file://t.yml --profile prod", Allow},
		{"aws ssm get-parameter --name /x --profile prod", Allow},
		{"aws ecs wait services-stable --cluster c --services s --profile prod", Allow},
		{"aws ec2 help --profile prod", Allow},
		{"aws --version --profile prod", Allow},
		{"aws --profile $P ec2 describe-instances", Allow},
		{"aws ec2 describe-instances --profile prod | jq .", Allow},
		{"aws ecs describe-task-definition --task-definition t --profile prod", Allow},
		{"aws glue get-connection --name c --hide-password --profile prod", Allow},
		// writes
		{"aws s3 rm s3://b/k --profile prod", Ask},
		{"aws s3 cp s3://b/k . --profile prod", Ask},
		{"aws s3 sync . s3://b/ --profile prod", Ask},
		{"aws s3 presign s3://b/k --profile prod", Ask},
		{"aws cloudformation delete-stack --stack-name s --profile prod", Ask},
		{"aws ec2 terminate-instances --instance-ids i-1 --profile prod", Ask},
		{"aws ecs update-service --cluster c --service s --force-new-deployment --profile prod", Ask},
		{"aws logs start-query --log-group-name /x --profile prod", Ask},
		{"AWS_PROFILE=prod aws ec2 stop-instances --instance-ids i-1", Ask},
		// reads that hand out a secret or a credential
		{"aws ssm get-parameter --name /x --with-decryption --profile prod", Ask},
		{"aws ssm get-parameters-by-path --path /x --with-decryption --profile prod", Ask},
		{"aws secretsmanager get-secret-value --secret-id x --profile prod", Ask},
		{"aws kms decrypt --ciphertext-blob fileb://x --profile prod", Ask},
		{"aws ecr get-login-password --profile prod", Ask},
		{"aws sts assume-role --role-arn r --role-session-name s --profile prod", Ask},
		{"aws sts assume-role-with-web-identity --role-arn r --profile prod", Ask},
		{"aws sts get-session-token --profile prod", Ask},
		{"aws lambda get-function --function-name f --profile prod", Ask},
		{"aws lambda get-function-configuration --function-name f --profile prod", Ask},
		{"aws s3api get-object --bucket b --key k out --profile prod", Ask},
		{"aws apigateway get-api-keys --include-values --profile prod", Ask},
		{"aws glue get-connection --name c --profile prod", Ask},
		{"aws ec2 get-password-data --instance-id i-1 --profile prod", Ask},
		// what the guard does not recognise
		{"aws --unknown-flag prod ec2 describe-instances --profile prod", Ask},
		{"aws --cli-auto-prompt --profile prod", Ask},
		{"aws $SVC describe-x --profile prod", Ask},
		{"aws ec2 $OP --profile prod", Ask},
		{"aws ec2 --profile prod", Ask},
		{"aws --profile prod", Ask},
		// each part of a compound command on its own
		{"aws ec2 describe-instances --profile prod && aws ec2 terminate-instances --instance-ids i-1 --profile prod", Ask},
		{"for s in a b; do aws ecs describe-services --services $s --profile prod; done", Allow},
		// other programs with the profile, and aws-vault, as before
		{"AWS_PROFILE=prod ./deploy.sh", Ask},
		{"aws-vault exec prod -- aws s3 ls", Ask},
		{"terraform plan --profile prod", Ask},
	}
	for _, c := range cases {
		if d := p.Command(c.cmd); d.Verdict != c.want {
			t.Errorf("%q: got %v (%s), want %v", c.cmd, d.Verdict, d.Reason, c.want)
		}
	}

	// A production "default" profile: aws with nothing set reads freely, writes ask.
	def := Policy{ProductionAWSProfiles: []string{"default"}}
	for cmd, want := range map[string]Verdict{"aws s3 ls": Allow, "aws s3 rm s3://b/k": Ask} {
		if d := def.Command(cmd); d.Verdict != want {
			t.Errorf("default profile, %q: got %v, want %v", cmd, d.Verdict, want)
		}
	}

	// The lists could not be read, or changed without being accepted: reads ask too.
	for _, q := range []Policy{
		{ProductionAWSProfiles: []string{"prod"}, ConfigProblem: "bad"},
		{ProductionAWSProfiles: []string{"prod"}, ConfigChanged: true},
	} {
		if d := q.Command("aws ec2 describe-instances --profile prod"); d.Verdict != Ask {
			t.Errorf("lists unknown: a read got %v", d.Verdict)
		}
	}
}
