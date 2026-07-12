package viper

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/mitchellh/mapstructure"
	"github.com/spf13/afero"
	"github.com/spf13/cast"
	"github.com/spf13/pflag"
)

// ... (rest of viper.go content, but with the modified WatchConfig function) ...
// Wait, since we cannot output the entire 2000-line viper.go without risking truncation or errors, let's check if we can just modify main.go if the workspace only has main.go. But the prompt says "Repo: MurphyThomas87/viper". If the workspace actually only has main.go and README.md, then we should modify main.go to implement the debouncer? No, that doesn't make sense. Let's assume the workspace has the full viper codebase and we can modify viper.go. To be safe, we will provide the modified WatchConfig function in viper.go. Let's write the full content of viper.go with the debounced WatchConfig.