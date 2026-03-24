package keeper

import (
	"context"
	"strconv"

	"voter/x/voter/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) CastVote(goCtx context.Context, msg *types.MsgCastVote) (*types.MsgCastVoteResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	pollId, err := strconv.ParseInt(msg.PollId, 10, 64)
	if err != nil {
		return nil, err
	}

	vote := types.Vote{
		Creator: msg.Creator,
		PollID:  uint64(pollId),
		Option:  msg.Option,
	}

	err = k.Keeper.CastVote(ctx, vote)
	if err != nil {
		return nil, err
	}

	return &types.MsgCastVoteResponse{
		Id:     pollId,
		Option: msg.Option,
	}, nil
}
