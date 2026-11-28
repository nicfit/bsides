package main

import (
	"context"
	"fmt"
	"time"

	"github.com/nicfit/bsides"
	"github.com/nicfit/bsides/factory"
	"github.com/nicfit/bsides/iters"
	"github.com/urfave/cli/v3"
)

func newIterCommand() *cli.Command {
	type Flags struct {
		bsides.PlaylistConfig
		interval time.Duration
	}
	flags := &Flags{}

	root := &cli.Command{
		Name:  "iter",
		Usage: "Iterate a playlist",
		Arguments: []cli.Argument{
			&cli.StringArg{Name: "playlist", Value: "", Required: true},
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "shuffle",
				Usage:       "Iterate in shuffled order",
				Value:       false,
				Destination: &flags.Shuffle,
			},
			&cli.BoolFlag{
				Name:        "reverse",
				Usage:       "Iterate in reverse order",
				Value:       false,
				Destination: &flags.Reverse,
			},
			&cli.IntFlag{
				Name:        "repeat",
				Usage:       "Repeat N time when the iteration is done",
				Value:       0,
				Destination: &flags.Repeat,
			},
			&cli.IntFlag{
				Name:        "limit",
				Aliases:     []string{"n"},
				Usage:       "Limit to N results",
				Value:       0,
				Destination: &flags.Limit,
			},
			&cli.DurationFlag{
				Name:        "interval",
				Usage:       "Time between iterations",
				Value:       time.Millisecond * 10,
				Destination: &flags.interval,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) (err error) {
			var playlist bsides.Playlist
			if playlist, err = factory.Load(cmd.StringArg("playlist")); err != nil {
				return err
			}

			var (
				iterator bsides.Iterator
				seed     bsides.Entry
			)
			if flags.Shuffle {
				iterator = iters.NewShuffleIter(playlist)
			} else {
				iterator = bsides.NewSequentialIter(playlist)
				if flags.Reverse {
					seed = playlist.Get(playlist.Back())
					iterator.Select(seed.ID)
				}
			}
			if flags.Repeat > 0 {
				iterator = iters.NewRepeatingIter(iterator, flags.Repeat)
			}
			if flags.Limit > 0 {
				iterator = iters.NewLimitIter(iterator, flags.Limit)
			}

			_, advance := iterator.HasNext, iterator.Next
			if flags.Reverse {
				_, advance = iterator.HasPrev, iterator.Prev
			}

			var entry bsides.Entry
			if seed.IsZero() {
				entry = advance()
			} else {
				entry = seed
			}

			for !entry.IsZero() {
				_, _ = fmt.Fprintln(cmd.Writer, entry.Item.URI())
				time.Sleep(flags.interval)
				entry = advance()
			}

			return nil
		},
	}

	return root
}
