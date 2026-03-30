package service

import (
	"context"
	"slices"

	"github.com/twitchtv/twirp"

	"github.com/livekit/protocol/livekit"
)

var conferenceMutedSources = []livekit.TrackSource{
	livekit.TrackSource_CAMERA,
	livekit.TrackSource_MICROPHONE,
}

var conferenceAllowedWithoutCamMic = []livekit.TrackSource{
	livekit.TrackSource_SCREEN_SHARE,
	livekit.TrackSource_SCREEN_SHARE_AUDIO,
}

type SetConferenceMediaPublishingRequest struct {
	Room                 string
	ExemptParticipantIDs []string
}

type SetConferenceMediaPublishingResponse struct {
	UpdatedParticipantIDs []string
}

// DisableConferenceCameraAndMicrophonePublishing disables camera/microphone publishing
// for all participants in the room except identities in ExemptParticipantIDs.
func (s *RoomService) DisableConferenceCameraAndMicrophonePublishing(ctx context.Context, req *SetConferenceMediaPublishingRequest) (*SetConferenceMediaPublishingResponse, error) {
	if req == nil || req.Room == "" {
		return nil, twirp.RequiredArgumentError("room")
	}

	list, err := s.ListParticipants(ctx, &livekit.ListParticipantsRequest{Room: req.Room})
	if err != nil {
		return nil, err
	}

	exempt := make(map[string]struct{}, len(req.ExemptParticipantIDs))
	for _, identity := range req.ExemptParticipantIDs {
		exempt[identity] = struct{}{}
	}

	res := &SetConferenceMediaPublishingResponse{
		UpdatedParticipantIDs: make([]string, 0, len(list.Participants)),
	}

	for _, participant := range list.Participants {
		if _, skip := exempt[participant.Identity]; skip {
			continue
		}

		permission := cloneParticipantPermission(participant.Permission)
		permission.CanPublish = true
		permission.CanPublishSources = slices.Clone(conferenceAllowedWithoutCamMic)

		if _, err = s.UpdateParticipant(ctx, &livekit.UpdateParticipantRequest{
			Room:       req.Room,
			Identity:   participant.Identity,
			Permission: permission,
		}); err != nil {
			return nil, err
		}

		for _, track := range participant.Tracks {
			if !slices.Contains(conferenceMutedSources, track.Source) {
				continue
			}
			if _, err = s.MutePublishedTrack(ctx, &livekit.MuteRoomTrackRequest{
				Room:     req.Room,
				Identity: participant.Identity,
				TrackSid: track.Sid,
				Muted:    true,
			}); err != nil {
				return nil, err
			}
		}

		res.UpdatedParticipantIDs = append(res.UpdatedParticipantIDs, participant.Identity)
	}

	return res, nil
}

// EnableConferenceCameraAndMicrophonePublishing allows all participants in the room
// to publish camera and microphone again.
func (s *RoomService) EnableConferenceCameraAndMicrophonePublishing(ctx context.Context, room string) (*SetConferenceMediaPublishingResponse, error) {
	if room == "" {
		return nil, twirp.RequiredArgumentError("room")
	}

	list, err := s.ListParticipants(ctx, &livekit.ListParticipantsRequest{Room: room})
	if err != nil {
		return nil, err
	}

	res := &SetConferenceMediaPublishingResponse{
		UpdatedParticipantIDs: make([]string, 0, len(list.Participants)),
	}

	for _, participant := range list.Participants {
		permission := cloneParticipantPermission(participant.Permission)
		permission.CanPublish = true
		permission.CanPublishSources = mergeTrackSources(permission.CanPublishSources, conferenceMutedSources...)

		if _, err = s.UpdateParticipant(ctx, &livekit.UpdateParticipantRequest{
			Room:       room,
			Identity:   participant.Identity,
			Permission: permission,
		}); err != nil {
			return nil, err
		}

		res.UpdatedParticipantIDs = append(res.UpdatedParticipantIDs, participant.Identity)
	}

	return res, nil
}

func cloneParticipantPermission(permission *livekit.ParticipantPermission) *livekit.ParticipantPermission {
	if permission == nil {
		return &livekit.ParticipantPermission{}
	}

	clone := *permission
	clone.CanPublishSources = slices.Clone(permission.CanPublishSources)
	return &clone
}

func mergeTrackSources(existing []livekit.TrackSource, add ...livekit.TrackSource) []livekit.TrackSource {
	if len(existing) == 0 {
		return slices.Clone(add)
	}

	merged := slices.Clone(existing)
	for _, src := range add {
		if !slices.Contains(merged, src) {
			merged = append(merged, src)
		}
	}
	return merged
}
