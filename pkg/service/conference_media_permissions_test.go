package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/rpc"
	"github.com/livekit/protocol/rpc/rpcfakes"

	"github.com/livekit/livekit-server/pkg/config"
	"github.com/livekit/livekit-server/pkg/routing/routingfakes"
	"github.com/livekit/livekit-server/pkg/service"
	"github.com/livekit/livekit-server/pkg/service/servicefakes"
)

func TestDisableConferenceCameraAndMicrophonePublishing(t *testing.T) {
	router := &routingfakes.FakeRouter{}
	allocator := &servicefakes.FakeRoomAllocator{}
	store := &servicefakes.FakeServiceStore{}
	roomClient := &rpcfakes.FakeTypedRoomClient{}
	participantClient := &rpcfakes.FakeTypedParticipantClient{}

	svc, err := service.NewRoomService(
		config.LimitConfig{},
		config.APIConfig{EnablePsrpcForGetListParticpants: true},
		router,
		allocator,
		store,
		nil,
		rpc.NewTopicFormatter(),
		roomClient,
		participantClient,
	)
	require.NoError(t, err)

	roomClient.ListParticipantsReturns(&livekit.ListParticipantsResponse{
		Participants: []*livekit.ParticipantInfo{
			{
				Identity: "alice",
				Permission: &livekit.ParticipantPermission{
					CanPublish: true,
				},
				Tracks: []*livekit.TrackInfo{
					{Sid: "TR_MIC", Source: livekit.TrackSource_MICROPHONE},
					{Sid: "TR_CAM", Source: livekit.TrackSource_CAMERA},
				},
			},
			{Identity: "moderator"},
		},
	}, nil)
	participantClient.UpdateParticipantReturns(&livekit.ParticipantInfo{}, nil)
	participantClient.MutePublishedTrackReturns(&livekit.MuteRoomTrackResponse{}, nil)

	ctx := service.WithGrants(context.Background(), &auth.ClaimGrants{Video: &auth.VideoGrant{RoomAdmin: true, Room: "test"}}, "")

	res, err := svc.DisableConferenceCameraAndMicrophonePublishing(ctx, &service.SetConferenceMediaPublishingRequest{
		Room:                 "test",
		ExemptParticipantIDs: []string{"moderator"},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"alice"}, res.UpdatedParticipantIDs)
	require.Equal(t, 1, participantClient.UpdateParticipantCallCount())
	require.Equal(t, 2, participantClient.MutePublishedTrackCallCount())

	_, _, updateReq, _ := participantClient.UpdateParticipantArgsForCall(0)
	require.Equal(t, "alice", updateReq.Identity)
	require.ElementsMatch(t,
		[]livekit.TrackSource{livekit.TrackSource_SCREEN_SHARE, livekit.TrackSource_SCREEN_SHARE_AUDIO},
		updateReq.Permission.CanPublishSources,
	)
}

func TestEnableConferenceCameraAndMicrophonePublishing(t *testing.T) {
	router := &routingfakes.FakeRouter{}
	allocator := &servicefakes.FakeRoomAllocator{}
	store := &servicefakes.FakeServiceStore{}
	roomClient := &rpcfakes.FakeTypedRoomClient{}
	participantClient := &rpcfakes.FakeTypedParticipantClient{}

	svc, err := service.NewRoomService(
		config.LimitConfig{},
		config.APIConfig{EnablePsrpcForGetListParticpants: true},
		router,
		allocator,
		store,
		nil,
		rpc.NewTopicFormatter(),
		roomClient,
		participantClient,
	)
	require.NoError(t, err)

	roomClient.ListParticipantsReturns(&livekit.ListParticipantsResponse{
		Participants: []*livekit.ParticipantInfo{
			{Identity: "alice", Permission: &livekit.ParticipantPermission{CanPublishSources: []livekit.TrackSource{livekit.TrackSource_SCREEN_SHARE}}},
			{Identity: "bob", Permission: &livekit.ParticipantPermission{CanPublishSources: []livekit.TrackSource{livekit.TrackSource_SCREEN_SHARE_AUDIO}}},
		},
	}, nil)
	participantClient.UpdateParticipantReturns(&livekit.ParticipantInfo{}, nil)

	ctx := service.WithGrants(context.Background(), &auth.ClaimGrants{Video: &auth.VideoGrant{RoomAdmin: true, Room: "test"}}, "")

	res, err := svc.EnableConferenceCameraAndMicrophonePublishing(ctx, "test")
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"alice", "bob"}, res.UpdatedParticipantIDs)
	require.Equal(t, 2, participantClient.UpdateParticipantCallCount())

	_, _, aliceReq, _ := participantClient.UpdateParticipantArgsForCall(0)
	require.ElementsMatch(t,
		[]livekit.TrackSource{livekit.TrackSource_SCREEN_SHARE, livekit.TrackSource_CAMERA, livekit.TrackSource_MICROPHONE},
		aliceReq.Permission.CanPublishSources,
	)
}
