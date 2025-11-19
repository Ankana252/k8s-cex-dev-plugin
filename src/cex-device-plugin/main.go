/*
 * Copyright 2021 IBM Corp.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * Author(s): Harald Freudenberger <freude@de.ibm.com>
 *
 * s390 zcrypt kubernetes device plugin
 * main function
 */

package main

import (
	"log"
	"os"
	"strconv"
	"time"
)

var (
	version    = "development"
	git_url    = "https://github.com/ibm-s390-cloud/k8s-cex-dev-plugin.git"
	git_commit = "unknown"

	MachineId = ""
)

func getenvstr(envvar, defaultval string) string {
	valstr, isset := os.LookupEnv(envvar)
	if isset {
		return valstr
	}
	return defaultval
}

func getenvint(envvar string, defaultval, minval, maxval int) int {
	valstr, isset := os.LookupEnv(envvar)
	if isset {
		valint, err := strconv.Atoi(valstr)
		if err != nil {
			log.Printf("Main: Invalid setting for %s: %q.  Using default value...\n", envvar, err)
			return defaultval
		}
		if valint < minval {
			return minval
		}
		if valint > maxval {
			return maxval
		}
		return valint
	}
	return defaultval
}

func main() {
	log.Println("Main: S390 k8s z crypto resources plugin starting in no-op mode")
	log.Println("Main: Skipping all CEX/AP/sysfs checks because this is a dev environment without hardware")

	for {
		log.Println("Wakie wakie!")
		time.Sleep(1 * time.Hour)
	}

}
