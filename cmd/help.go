package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

// helpWidth is the column help texts are wrapped at.
const helpWidth = 80

// wrapText breaks the paragraphs of text into lines of at most width columns.
// Lines that start with a space - lists and examples - are kept as they are.
func wrapText(text string, width int) string {
	var out, paragraph []string
	flush := func() {
		line := ""
		for _, word := range paragraph {
			switch {
			case line == "":
				line = word
			case len(line)+1+len(word) > width:
				out = append(out, line)
				line = word
			default:
				line += " " + word
			}
		}
		if line != "" {
			out = append(out, line)
		}
		paragraph = nil
	}

	for line := range strings.SplitSeq(text, "\n") {
		if line == "" || strings.HasPrefix(line, " ") {
			flush()
			out = append(out, line)
			continue
		}
		paragraph = append(paragraph, strings.Fields(line)...)
	}
	flush()
	return strings.Join(out, "\n")
}

// finishHelp wraps every description, so that each can be written as plain
// paragraphs, and gives the flags cobra adds by itself a description in the
// style of the others: a capitalised phrase.
func finishHelp(cmd *cobra.Command) {
	cmd.Long = wrapText(cmd.Long, helpWidth)
	cmd.InitDefaultHelpFlag()
	if flag := cmd.Flags().Lookup("help"); flag != nil {
		flag.Usage = "Show help for " + cmd.Name()
	}
	if !cmd.HasParent() {
		cmd.InitDefaultVersionFlag()
		if flag := cmd.Flags().Lookup("version"); flag != nil {
			flag.Usage = "Print the version of " + cmd.Name()
		}
	}
	for _, sub := range cmd.Commands() {
		finishHelp(sub)
	}
}
