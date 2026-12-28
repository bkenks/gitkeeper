package app

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"github.com/bkenks/gitkeeper/internal/commands"
	"github.com/bkenks/gitkeeper/internal/constants"
	"github.com/bkenks/gitkeeper/internal/domain"
	"github.com/bkenks/gitkeeper/internal/events"
	"github.com/bkenks/gitkeeper/internal/repomgr"
	"github.com/bkenks/gitkeeper/internal/styles"
)

// cloneBatch counts the clones in flight for the footer's progress bar.
type cloneBatch struct {
	total, done, failed int
	progress            progress.Model
}

// startClones clones each pasted URL as given and returns to the repo list.
func (m *ModelManager) startClones(urls []string) tea.Cmd {
	var clones []repomgr.Clone
	var bad int
	seen := map[string]bool{}
	for _, raw := range urls {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		clone, err := repomgr.NewClone(raw)
		if err != nil {
			bad++
			continue
		}
		if seen[clone.Key] {
			continue // the same repo pasted twice would clone into one directory
		}
		seen[clone.Key] = true
		clones = append(clones, clone)
	}

	var badURLs tea.Cmd
	if bad > 0 {
		badURLs = commands.ToastCmd(events.ToastError, fmt.Sprintf("%d url(s) couldn't be parsed", bad))
	}
	m.clones.total, m.clones.done, m.clones.failed = len(clones), 0, 0
	return tea.Batch(badURLs, commands.SetState(domain.StateMain),
		commands.CloneReposExecCmd(m.cfg.RepoRoot(), clones))
}

// finishClone counts one clone's result, reporting on the batch after the last.
func (m *ModelManager) finishClone(err error) tea.Cmd {
	batch := &m.clones
	batch.done++
	if err != nil {
		batch.failed++
	}
	if batch.done < batch.total {
		return nil
	}
	return tea.Batch(commands.RefreshReposCmd(m.cfg), commands.ToastCmd(events.ToastInfo,
		fmt.Sprintf("cloned %d/%d", batch.total-batch.failed, batch.total)))
}

// view draws a gradient bar while a clone batch is in flight. Empty once every
// repo is done, so the final summary toast can take the footer.
func (b *cloneBatch) view() string {
	if b.done >= b.total {
		return ""
	}
	b.progress.SetWidth(styles.ProgressBarWidth(constants.WindowSize.Width))
	label := styles.Subtle(fmt.Sprintf(" cloning %d/%d", b.done+1, b.total))
	return "  " + b.progress.ViewAs(float64(b.done)/float64(b.total)) + label
}
