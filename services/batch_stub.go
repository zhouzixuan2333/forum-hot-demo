package services

type BatchService struct{}

func NewBatchService() *BatchService { return &BatchService{} }

type BatchLikeResult struct {
	TopicID  int64  `json:"topic_id"`
	Success  bool   `json:"success"`
	ErrorMsg string `json:"error_msg,omitempty"`
}

func (s *BatchService) BatchLikeTopics(userID int64, topicIDs []int64) []BatchLikeResult {
	results := make([]BatchLikeResult, len(topicIDs))
	for i, id := range topicIDs {
		results[i] = BatchLikeResult{TopicID: id, Success: true}
	}
	return results
}
