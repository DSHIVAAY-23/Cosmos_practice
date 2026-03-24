package keeper

import (
	"context"

	"voter/x/voter/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreatePoll(goCtx context.Context, msg *types.MsgCreatePoll) (*types.MsgCreatePollResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Get the module account address
	moduleAcct := k.authKeeper.GetModuleAddress(types.ModuleName)
	if moduleAcct == nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnknownAddress, "module account does not exist")
	}

	// Parse and validate the payment
	feeCoins, err := sdk.ParseCoinsNormalized("200token")
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidCoins, "invalid fee amount")
	}

	// Get creator's address
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, "invalid creator address")
	}

	// Check if creator has enough balance
	spendableCoins := k.bankKeeper.SpendableCoins(ctx, creator)
	if !spendableCoins.IsAllGTE(feeCoins) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInsufficientFunds, "insufficient funds to pay for poll creation")
	}

	// Transfer the fee
	if err := k.bankKeeper.SendCoins(ctx, creator, moduleAcct, feeCoins); err != nil {
		return nil, errorsmod.Wrap(err, "failed to pay poll creation fee")
	}

	// Validate poll options
	if len(msg.Options) < 2 {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "poll must have at least 2 options")
	}

	poll := types.Poll{
		Creator: msg.Creator,
		Title:   msg.Title,
		Options: msg.Options,
	}

	id := k.AppendPoll(ctx, poll)
	return &types.MsgCreatePollResponse{
		Id:    int32(id),
		Title: msg.Title,
	}, nil
}
