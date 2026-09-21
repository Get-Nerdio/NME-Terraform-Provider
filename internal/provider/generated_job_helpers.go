package provider

import (
	"context"
	"fmt"
	"strings"
	"time"

	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

const (
	generatedJobPollInterval = 5 * time.Second
	generatedJobPollTimeout  = 45 * time.Minute
)

func waitGeneratedJob(ctx context.Context, apiClient *nmeapi.Client, response *nmeapi.ResponseWithJob) error {
	if response == nil {
		return nil
	}
	return waitGeneratedJobID(ctx, apiClient, response.Job.ID)
}

func waitGeneratedRbacAssignmentJob(ctx context.Context, apiClient *nmeapi.Client, response *nmeapi.ResponseWithJobAndRbacAssignment) error {
	if response == nil {
		return nil
	}
	return waitGeneratedJobID(ctx, apiClient, response.Job.ID)
}

func waitGeneratedScriptedActionJob(ctx context.Context, apiClient *nmeapi.Client, response *nmeapi.ResponseWithJobAndScriptedAction) error {
	if response == nil {
		return nil
	}
	return waitGeneratedJobID(ctx, apiClient, response.Job.ID)
}

func waitGeneratedScriptedActionsGroupJob(ctx context.Context, apiClient *nmeapi.Client, response *nmeapi.ResponseWithJobAndScriptedActionsGroup) error {
	if response == nil {
		return nil
	}
	return waitGeneratedJobID(ctx, apiClient, response.Job.ID)
}

func waitGeneratedHostPoolScriptedActionProfileJob(ctx context.Context, apiClient *nmeapi.Client, response *nmeapi.ResponseWithJobAndHostPoolScriptedActionProfile) error {
	if response == nil {
		return nil
	}
	return waitGeneratedJobID(ctx, apiClient, response.Job.ID)
}

func waitGeneratedHostPoolVmDeploymentProfileJob(ctx context.Context, apiClient *nmeapi.Client, response *nmeapi.ResponseWithJobAndHostPoolVmDeploymentProfile) error {
	if response == nil {
		return nil
	}
	return waitGeneratedJobID(ctx, apiClient, response.Job.ID)
}

func waitGeneratedHostPoolRdpProfileJobs(ctx context.Context, apiClient *nmeapi.Client, response *nmeapi.ResponseWithMultipleJobsAndHostPoolRdpProfile) error {
	if response == nil {
		return nil
	}
	for _, job := range response.Jobs {
		if err := waitGeneratedJobID(ctx, apiClient, job.ID); err != nil {
			return err
		}
	}
	return nil
}

func waitGeneratedJobID(ctx context.Context, apiClient *nmeapi.Client, jobID int32) error {
	if jobID == 0 {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, generatedJobPollTimeout)
	defer cancel()

	ticker := time.NewTicker(generatedJobPollInterval)
	defer ticker.Stop()

	for {
		job, err := apiClient.NmeJobGet(ctx, nmeapi.NmeJobGetParams{JobId: jobID})
		if err != nil {
			return fmt.Errorf("unable to read job %d: %s", jobID, generatedClientErrorDetail(err))
		}
		if job == nil {
			return fmt.Errorf("job %d returned an empty response", jobID)
		}

		switch job.JobStatus {
		case nmeapi.JobStatusEnumCompleted:
			return nil
		case nmeapi.JobStatusEnumFailed, nmeapi.JobStatusEnumCancelled:
			return generatedJobFailure(ctx, apiClient, jobID, job.JobStatus)
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("timed out waiting for job %d to complete: %w", jobID, ctx.Err())
		case <-ticker.C:
		}
	}
}

func generatedJobFailure(ctx context.Context, apiClient *nmeapi.Client, jobID int32, status nmeapi.JobStatusEnum) error {
	tasks, err := apiClient.NmeJobTasksGet(ctx, nmeapi.NmeJobTasksGetParams{JobId: jobID})
	if err != nil {
		return fmt.Errorf("job %d ended with status %s; unable to read job tasks: %s", jobID, status, generatedClientErrorDetail(err))
	}

	var details []string
	for _, task := range tasks {
		plain := strings.TrimSpace(task.ResultPlain)
		if plain == "" {
			continue
		}
		if task.Name != "" {
			plain = fmt.Sprintf("%s: %s", task.Name, plain)
		}
		details = append(details, plain)
	}

	if len(details) == 0 {
		return fmt.Errorf("job %d ended with status %s", jobID, status)
	}
	return fmt.Errorf("job %d ended with status %s: %s", jobID, status, strings.Join(details, "; "))
}
