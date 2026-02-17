package cacli

import "fmt"

func parentName(project, location string) string {
	return fmt.Sprintf("projects/%s/locations/%s", project, location)
}

func dataAgentName(project, location, agentID string) string {
	return fmt.Sprintf("%s/dataAgents/%s", parentName(project, location), agentID)
}

func conversationName(project, location, conversationID string) string {
	return fmt.Sprintf("%s/conversations/%s", parentName(project, location), conversationID)
}
