/*
 * Copyright (c) 2022-2023, NVIDIA CORPORATION.  All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package main

import (
	cdiapi "tags.cncf.io/container-device-interface/pkg/cdi"
)

type CDIHandler interface {
	CreateStandardDeviceSpecFile(allocatable AllocatableDevices) error
	CreateClaimSpecFile(claimUID string, preparedDevices PreparedDevices) error
	DeleteClaimSpecFile(claimUID string) error
	GetStandardDevice(device *AllocatableDevice) string
	GetClaimDevice(claimUID string, device *AllocatableDevice, containerEdits *cdiapi.ContainerEdits) string
}
