// This file contains the data subcommands (add, get, edit, delete).
package cli

import (
	"encoding/base64"
	"fmt"
	"log/slog"
	"strings"

	"github.com/kirillshkro/gophkeeper/internal/client"
	"github.com/kirillshkro/gophkeeper/internal/data"
)

// CmdAdd creates a data item on the server.
//
// CmdAdd requires the --type (text or binary) and --content flags. For
// binary items the content is the base64-encoded payload. On success it logs
// the created item (its ID and type). It returns an error wrapped with
// ErrUsage when the flags are missing or invalid and the error of the client
// otherwise.
func CmdAdd(c client.Client, opts *Options) error {
	item, err := newItem(opts)
	if err != nil {
		return err
	}
	if err := c.CreateData(item); err != nil {
		return err
	}
	slog.Info("data created", "id", item.ID(), "type", item.Type())
	return nil
}

// newItem creates the item to add from the options.
//
// newItem returns an error wrapped with ErrUsage when the --type or the
// --content flag is not given, the type is unknown or the content is not
// base64-encoded (for binary items).
func newItem(opts *Options) (data.Item, error) {
	if opts.ItemType == "" || opts.Content == "" {
		return nil, fmt.Errorf("%w: add requires the --type and --content flags", ErrUsage)
	}
	switch opts.ItemType {
	case "text":
		return data.NewText(opts.Content, data.Metadata{})
	case "binary":
		b, err := base64.StdEncoding.DecodeString(opts.Content)
		if err != nil {
			return nil, fmt.Errorf("%w: --content must be base64-encoded for binary items", ErrUsage)
		}
		return data.NewBinary(b, data.Metadata{})
	default:
		return nil, fmt.Errorf("%w: unknown item type %q (supported: text, binary)", ErrUsage, opts.ItemType)
	}
}

// CmdGet prints the item with the given ID (the first positional argument).
//
// CmdGet returns an error wrapped with ErrUsage when the item ID is not
// given and the error of the client otherwise.
func CmdGet(c client.Client, opts *Options) error {
	if len(opts.Args) == 0 {
		return fmt.Errorf("%w: get requires an item ID", ErrUsage)
	}
	item, err := c.GetData(opts.Args[0])
	if err != nil {
		return err
	}
	printItem(item)
	return nil
}

// CmdEdit updates the content of the item with the given ID (the first
// positional argument).
//
// CmdEdit requires the --content flag. The content is applied to text and
// binary items (for binary items it is the base64-encoded payload). Note
// that the server cannot update an item with the version 1: such an update
// fails with an error wrapped with client.ErrServer. It returns an error
// wrapped with ErrUsage when the item ID or the content is not given or the
// item type is not supported and the error of the client otherwise.
func CmdEdit(c client.Client, opts *Options) error {
	if len(opts.Args) == 0 {
		return fmt.Errorf("%w: edit requires an item ID", ErrUsage)
	}
	if opts.Content == "" {
		return fmt.Errorf("%w: edit requires the --content flag", ErrUsage)
	}
	item, err := c.GetData(opts.Args[0])
	if err != nil {
		return err
	}
	if err := setContent(item, opts.Content); err != nil {
		return err
	}
	if err := c.UpdateData(item.ID(), item); err != nil {
		return err
	}
	slog.Info("data updated", "id", item.ID())
	return nil
}

// CmdDelete deletes the item with the given ID (the first positional
// argument).
//
// CmdDelete returns an error wrapped with ErrUsage when the item ID is not
// given and the error of the client otherwise.
func CmdDelete(c client.Client, opts *Options) error {
	if len(opts.Args) == 0 {
		return fmt.Errorf("%w: delete requires an item ID", ErrUsage)
	}
	if err := c.DeleteData(opts.Args[0]); err != nil {
		return err
	}
	slog.Info("data deleted", "id", opts.Args[0])
	return nil
}

// setContent updates the content of the item with the given value. For
// binary items the content is the base64-encoded payload. It returns an error
// wrapped with ErrUsage when the content is empty, is not base64-encoded
// (for binary items) or the item type is not supported.
func setContent(item data.Item, content string) error {
	switch v := item.(type) {
	case *data.Text:
		if strings.TrimSpace(content) == "" {
			return fmt.Errorf("%w: the content must not be empty", ErrUsage)
		}
		v.Content = content
	case *data.Binary:
		b, err := base64.StdEncoding.DecodeString(content)
		if err != nil || len(b) == 0 {
			return fmt.Errorf("%w: --content must be a non-empty base64-encoded payload for binary items", ErrUsage)
		}
		v.Data = b
	default:
		return fmt.Errorf("%w: the content update is supported only for text and binary items", ErrUsage)
	}
	return nil
}

// printItem logs the item to the terminal through the default logger.
//
// printItem never reveals secrets: for text items the content is shown, for
// the other types the safe summary (see data.Summary) is used.
func printItem(item data.Item) {
	switch v := item.(type) {
	case *data.Text:
		slog.Info("item", "id", v.ID(), "type", v.Type(), "version", v.Version(), "content", v.Content)
	default:
		slog.Info("item", "id", item.ID(), "type", item.Type(), "version", item.Version(), "summary", data.Summary(item))
	}
}
